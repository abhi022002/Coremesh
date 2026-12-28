# Insert Record — Design Document

## 1. Problem

Currently, `RecordService.Insert` returns fake records without interacting with Aerospike.

In the final implementation, we need to validate incoming records against the vault schema, generate record IDs and tokens, store the data in Aerospike, and return the inserted records.

## 2. Purpose and Scope

The goal is to implement a reliable Insert operation that:

- Verifies that the given `vault_id` exists and the `table_name` belongs to that vault.
- Verifies that every field in `data` matches a column defined in the vault schema, including its name and data type.
- Generates unique record IDs and tokens.
- Stores record details in the `records` set and token mappings in the `tokens` set.
- Handles write failures and cleans up incomplete records and tokens.

Only Insert is covered. Get, Update, Delete, and Detokenize remain fake for now. Unique columns and upsert are also out of scope.

## 3. Architecture and Validation

### Validator

- Check that `vault_id` and `table_name` are present and valid.
- Verify that the vault exists and the table belongs to it.
- Check column names and data types against the vault schema.
- Reject empty or invalid records.
- Validate each record independently so that an invalid record does not prevent other valid records from being processed.

### Builder

- Generate a UUID v4 `record_id` for each valid record.
- Generate a UUID v4 token for each supplied column.
- Prepare record and token entities for storage.

### DB Service

- Write records and tokens using `CREATE_ONLY`.
- If an ID collision occurs, request a newly generated ID or token from the Builder.
- Retry up to 3 times after the initial attempt, only for key-collision errors.
- Save the record and its tokens in Aerospike.

### Data Type Validation

1. Validate every incoming field against the corresponding column type defined in the vault schema.
2. Since `structpb` represents JSON numbers as `float64`, perform numeric validation using this representation.
3. Reject `NaN`, positive infinity, and negative infinity for all numeric fields.
4. Reject explicit JSON `null` values for all supported column types (`int`, `float`, `string`, and `bool`).
5. Apply the following type-specific rules:
   - **`int`:** Accept only whole numbers without a fractional part (e.g., `5.0`), within the supported integer range. Reject fractional values such as `5.5`.
   - **`float`:** Accept any finite numeric value, including whole numbers (e.g., `5`).
   - **`string`:** Accept only string values.
   - **`bool`:** Accept only boolean values (`true` or `false`).
6. Allow optional schema columns to be omitted. Validate and store only the columns supplied in the request.

### Error Handling

- Request-level errors, such as missing or invalid `vault_id` or `table_name`, reject the entire request.
- Record-level errors, such as empty data, unknown columns or invalid data types, affect only the corresponding record.
- Continue processing other records even if one record fails validation.
- Return the result of each record using `RecordResponseObject`.
- Use its `error` and `http_code` fields to communicate individual record failures.

## 4. IDs, Tokens and Storage Design

### 4.1. ID and Token Generation

- Every inserted record gets a UUID v4 `record_id`.
- Every supplied column value gets its own UUID v4 token.
- UUIDs are generated using `github.com/google/uuid`.

### 4.2. Record Storage (`records` set)

One Aerospike record represents one inserted record.

| Bin | Purpose |
|---|---|
| `vault_id` | Owning vault |
| `table_id` | Owning table |
| `data` | Column ID mapped to its original value |
| `tokens` | Column ID mapped to its generated token |
| `state` | `pending` or `active` |
| `schema_version` | Vault schema version used during validation |

**Aerospike primary key:** Record UUID (`record_id`).

### 4.3. Token Storage (`tokens` set)

One Aerospike record represents one token.

| Bin | Purpose |
|---|---|
| `vault_id` | Owning vault |
| `table_id` | Owning table |
| `record_id` | Associated record |
| `column_id` | Associated column |
| `value` | Original column value |

**Aerospike primary key:** Token UUID.

### 4.4. Storage Decisions

- Use the record UUID and token UUID as their respective Aerospike primary keys.
- Store values using column IDs rather than column names, so column renaming does not affect existing records.
- The `data` map stores the original values of all supplied columns.
- The `tokens` map stores one token for each supplied column. Both maps must contain matching column IDs.
- Keep bin names within Aerospike's 15-character limit.

## 5. Write Strategy and Failure Handling

### Write Sequence

1. **Create the record:** Write the record to the `records` set with state `pending`.
2. **Create tokens:** Write one token per supplied column to the `tokens` set using `CREATE_ONLY`.
3. **Activate the record:** Once all token writes succeed, conditionally update the record's `tokens` map with the final generated tokens and change its state from `pending` to `active`. The update must verify that the record is still pending and its schema version matches the expected version.
4. **Return success:** Return the record ID, tokens and original data.

If a token collision occurs, generate a replacement token and retry. The final token map stored in the record must contain the replacement token.

### Failure Handling

- If any token write fails, attempt to delete the tokens that were successfully written and the pending record.
- Keep the record non-active during cleanup.
- If cleanup fails, leave the record in a non-active state so that incomplete inserts can be identified for later recovery.
- Do not return success unless all token writes and the activation step succeed.

### Write Policies

- Use `CREATE_ONLY` when creating records and tokens to prevent accidental overwrites.
- Use conditional updates when activating records.
- Use bounded timeouts for database operations.
- Enable `SendKey` where required.
- Use the configured Aerospike namespace for record and token storage.

## 6. Concurrency and Performance

- Generate separate record IDs and tokens for each record.
- Do not share or modify the same request data across workers.
- Use the same vault schema while validating records.
- Before activating a record, check that the vault still exists and its schema has not changed.
- Use a limited number of workers to process records at the same time.
- Keep results in the same order as the input records.

## 7. Error Handling

### RPC-Level Errors

| Scenario | gRPC Code |
|---|---|
| Vault or table not found | `NotFound` |
| Missing or invalid vault ID or table name | `InvalidArgument` |
| Empty records slice | `InvalidArgument` |
| More than 100 records | `InvalidArgument` |
| Unexpected request-level internal failure | `Internal` |

### Per-Record Errors

These errors are returned through the individual `RecordResponseObject`, without rejecting other records.

| Scenario | HTTP Code |
|---|---|
| Empty record data | `400` |
| Unknown column | `400` |
| Incorrect data type or explicit null | `400` |
| Record ID or token collision after retries | `500` |
| Record or token persistence failure | `500` |

### Proposed Messages in `internal/errors/message.go`

- `MsgRecordsRequired`
- `MsgTooManyRecords`
- `MsgRecordDataRequired`
- `MsgUnknownColumn`
- `MsgInvalidRecordDataType`
- `MsgTokenCreationFailed`
- `MsgRecordCreationFailed`

### Response Behaviour

- Successful records return `record_id`, `tokens`, and original data.
- Failed records return an appropriate `error` and `http_code`.
- Failed records should not return record IDs or tokens for incomplete inserts.
- The `http_code` field represents the HTTP status for the individual record result. It is separate from the overall gRPC status returned by the RPC.

## 8. Testing and Future Work

Tests should cover:

- Record ID and token generation.
- Valid records and incorrect data types.
- Integer and float conversion behaviour.
- Explicit null values and omitted columns.
- Empty records and unknown columns.
- Missing or invalid vault IDs and table names.
- Token and record ID collisions, including retry behaviour.
- Successful record and token persistence.
- Partial failures and cleanup.
- Conditional record activation.
- Multiple and concurrent inserts.
- Schema changes during insertion.
- Response ordering.
- Correct response fields for successful and failed records.

Automated recovery of pending records, idempotency support, and batch-write optimization can be considered later. Get, Update, Delete, and Detokenize will be implemented separately.