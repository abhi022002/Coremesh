# Insert Record — Design Document

## 1. Problem

Currently, `RecordService.Insert` returns fake records without saving anything in Aerospike.

The actual implementation must validate incoming records against the vault schema, generate record IDs and tokens, save the records and token mappings in Aerospike, and return the inserted records.

## 2. Purpose

The implementation will:

- Check whether the vault exists and the table belongs to it.
- Validate incoming record fields against the vault schema.
- Generate a unique record ID and a token for each supplied column.
- Store record data in the `records` set and token mappings in the `tokens` set.
- Handle write failures, collisions and incomplete inserts.
- Return the result of each record separately.

A request can contain multiple records, but all records must belong to one table.

## 3. Architecture and Responsibilities

The insertion flow follows:

`RecordService → Validator → Builder → DB Service → Aerospike`

### 3.1 RecordService — Main Flow

- Receive the Insert request.
- Fetch the vault using `vault_id`.
- Check whether the requested table belongs to the vault.
- Pass the vault schema and records to Validator.
- Coordinate record and token generation through Builder.
- Coordinate database writes, retries and activation through DB Service.
- Fetch the vault again before activation to check whether its schema version has changed.
- Manage batch processing and keep the response order the same as the request.
- Build the final response.

RecordService handles vault reads and retry decisions.

### 3.2 Validator — Validation

- Check column names against the supplied vault schema.
- Check the data type of every supplied field.
- Reject empty records and unknown columns.
- Validate each record separately.
- Return validation errors for individual records.

Validator must not access Aerospike or fetch vault information. It only checks records against the schema provided by RecordService.

### 3.3 Builder — Entity Creation

- Generate a UUID v4 `record_id` for each record.
- Generate a UUID v4 token for every supplied column.
- Generate replacement tokens when requested by RecordService.
- Create record and token entities in the format expected by DB Service.
- Add an `attempt_id` to identify the current insertion attempt.

Builder must not perform database operations or validation.

### 3.4 DB Service — Database Operations

- Save record entities in the `records` set.
- Save token entities in the `tokens` set.
- Use `CREATE_ONLY` when creating records and tokens.
- Report key collisions and identify the affected column.
- Track which tokens were saved during an insertion attempt.
- Clean up entities written during a failed attempt.
- Keep incomplete records in the non-active state.
- Activate records using a conditional update.
- Return clear errors describing the failure and cleanup result.

DB Service must not generate replacement IDs or tokens, fetch vault information, or manage retries.

### 3.5 Aerospike — Storage

- Store records and tokens in their respective sets.
- Apply the write policies configured by DB Service.

## 4. Data Validation

Every supplied field must match a column in the vault schema.

### 4.1 Supported Data Types

| Schema type | Accepted values | Rejected values |
|---|---|---|
| `int` | Whole numbers within the supported integer range, including `5.0` | `5.5`, strings, booleans |
| `float` | Finite numbers, including whole numbers | Strings, booleans, NaN, positive or negative infinity |
| `string` | String values | Numbers, booleans |
| `bool` | Boolean values | Strings, numbers |

Additional rules:

- `structpb` represents JSON numbers as `float64`.
- Integer values must be whole numbers and within the supported integer range.
- JSON `null` is rejected for all four data types.
- Optional columns can be left out.
- Only supplied columns are checked and stored.
- Unknown column names are rejected.
- Empty record data is rejected.

### 4.2 Validation Rules

Validation happens separately for every record.

If one record fails validation, other valid records in the same request can still be processed.

## 5. IDs, Tokens and Storage Design

### 5.1 ID and Token Generation

- Generate one UUID v4 `record_id` per record.
- Generate one UUID v4 token per supplied column.
- Generate a new token only when a token collision occurs.
- Use `github.com/google/uuid` for UUID generation.
- Generate an `attempt_id` to identify the current insertion attempt and help with safe cleanup.

### 5.2 Records Set

One Aerospike record is stored for each inserted record.

**Primary key:** `record_id`

| Bin | Description |
|---|---|
| `vault_id` | Owning vault ID |
| `table_id` | Owning table ID |
| `data` | Column ID mapped to the original value |
| `tokens` | Column ID mapped to its generated token |
| `state` | `pending` or `active` |
| `schema_version` | Schema version used during validation |
| `attempt_id` | Current insertion attempt ID |

### 5.3 Tokens Set

One Aerospike record is stored for every supplied column value.

**Primary key:** Token UUID.

| Bin | Description |
|---|---|
| `vault_id` | Owning vault ID |
| `table_id` | Owning table ID |
| `record_id` | Associated record ID |
| `column_id` | Associated column ID |
| `value` | Original column value |
| `attempt_id` | Current insertion attempt ID |

### 5.4 Storage Rules

- Record IDs and token IDs are UUID v4 values.
- Original values are stored in the records set.
- Token mappings are stored separately in the tokens set.
- Data and token maps use column IDs instead of column names.
- Both maps contain matching column IDs for supplied fields.
- Bin names must follow Aerospike's 15-character limit.

## 6. Write Strategy and Failure Handling

### 6.1 Insertion Steps

For each valid record:

1. Builder generates a record ID, attempt ID and initial tokens.
2. DB Service creates the record in the `records` set with `state = pending`, using `CREATE_ONLY`.
3. DB Service writes one token entity per supplied column, also using `CREATE_ONLY`.
4. If a token collision occurs, DB Service reports the affected column to RecordService.
5. RecordService asks Builder to generate a replacement token for that column.
6. DB Service tries to save the replacement token.
7. Once all tokens are saved, RecordService fetches the vault again and checks that it still exists and its schema version has not changed.
8. DB Service updates the pending record to `state = active` and saves the final token map.
9. After successful activation, RecordService returns the inserted record.

The final token map must contain the tokens that were successfully saved, including replacement tokens.

### 6.2 Retry Rules

- Retry only key collisions.
- Allow a maximum of **3 attempts per collided key, including the first attempt**.
- Do not retry normal database failures or schema mismatches.
- RecordService handles retries.
- Builder generates replacement tokens.
- DB Service handles database writes and reports their results.

A token collision must not require generating a new record ID or rewriting tokens that were already saved.

### 6.3 Cleanup

When an insertion fails:

- DB Service tracks the tokens successfully written during that insertion attempt.
- DB Service deletes only entities it can verify belong to that attempt.
- Before deleting a token, check that its `record_id` and `attempt_id` match.
- Before deleting a record, check that its `attempt_id` matches.
- Never delete an entity belonging to another insertion attempt.
- Keep the record non-active if the insertion cannot finish.

Cleanup may fail. In that case, incomplete records or unused tokens may remain in Aerospike.

These failures must be reported clearly. A future recovery process can find and clean up old pending records and unused tokens.

### 6.4 DB Error Types

DB Service should return clear error types instead of separate true/false values.

| Error | Meaning | RecordService action |
|---|---|---|
| `ErrKeyCollisionClean` | Key collision; cleanup completed | Retry the collided key |
| `ErrKeyCollisionDirty` | Key collision; cleanup failed | Stop insertion and report failure |
| `ErrSchemaMismatch` | Vault schema changed before activation | Stop insertion |
| `ErrWriteFailed` | Database write failed | Stop insertion and report failure |

The error must provide enough information to identify the collided column and cleanup result.

### 6.5 Aerospike Write Policies

The Aerospike adapter must document how the following settings are used:

- `RecordExistsAction`: Use `CREATE_ONLY` when creating new records.
- `GenerationPolicy`: Use generation checks when updating an existing record.
- `SendKey`: Configure whether the user key is stored and returned.
- Bin-level conditions: Check fields such as `state` and `attempt_id` where supported.
- Conditional deletion: Check ownership before deleting an entity.

Aerospike can check and update individual records, but it cannot atomically check the vault record and update a separate record across different keys.

## 7. Concurrency and Schema Checks

### 7.1 Batch Processing with Workers

When a request contains multiple records, RecordService processes them using a worker pool.

For the initial implementation, we will use **5 workers**.

The worker pool works as follows:

1. RecordService receives the records in the Insert request.
2. It creates a queue containing the records waiting to be processed.
3. It starts 5 workers (goroutines in Go).
4. Each worker picks one record from the queue and processes its complete insertion flow.
5. When a worker finishes, it picks the next waiting record.
6. This continues until all records have been processed.

**Example:**

Suppose a request contains 100 records.

- 5 workers start processing the first 5 records.
- The remaining 95 records wait in the queue.
- When Worker 1 finishes its record, it picks the next waiting record.
- Other workers continue doing the same.
- Processing continues until the queue is empty.

This means a maximum of 5 records are processed at the same time. We do not create 100 workers or threads for 100 records.

Each worker handles its record independently, including:

- Validation result for that record.
- Record and token generation.
- Database writes.
- Token collision retries.
- Cleanup if insertion fails.

One record failing must not stop the other workers.

The final responses must follow the same order as the records in the original request, even if some workers finish earlier than others.

The worker count will be kept configurable so it can be changed later if needed.

### 7.2 RPC Deadlines and Timeouts

A gRPC request has a deadline, which limits how long the request can run.

For example, if the request has only 2 seconds remaining, we should not start another retry if there is not enough time to complete it.

Therefore:

- Database operations must have time limits.
- Cleanup operations must also have time limits.
- Workers must check the remaining request time before starting another retry.
- No new work should be started when the request deadline has expired.

This prevents workers from continuing unnecessary operations after the request has timed out.

### 7.3 Schema Checks

RecordService fetches the vault schema before validation and fetches it again before activation.

The schema version used during validation is stored in the record.

If the vault no longer exists or its schema version has changed, the record must not be activated.

**Known limitation:** The vault check and record activation are two separate operations. The schema could change between them. Aerospike does not support one atomic check across the vault and record keys.

A stronger method is needed to completely prevent this race. The initial implementation must document this limitation.

## 8. Error Handling and Response

### 8.1 Request-Level Errors

These errors reject the entire request.

| Condition | gRPC status |
|---|---|
| Missing or invalid `vault_id` | `InvalidArgument` |
| Missing or invalid `table_name` | `InvalidArgument` |
| Vault not found | `NotFound` |
| Table not found in vault | `NotFound` |
| Empty records slice | `InvalidArgument` |
| More than 100 records | `InvalidArgument` |
| Unexpected request-level failure | `Internal` |

### 8.2 Record-Level Errors

These errors affect only the corresponding record.

| Condition | HTTP code |
|---|---:|
| Empty record data | 400 |
| Unknown column | 400 |
| Invalid data type or null value | 400 |
| Record ID or token collision after retries | 500 |
| Record or token write failure | 500 |
| Cleanup failure | 500 |
| Schema mismatch before activation | 500 |

### 8.3 Response Rules

Each `RecordResponseObject` must represent either a successful insertion or a failure.

**Successful insertion:**
- `record_id`
- `tokens`
- `data`

**Failed insertion:**
- `error`
- `http_code`

Rules:

- Failed insertions must not return partial record IDs or token mappings as successful results.
- If cleanup fails, the error must clearly mention the cleanup failure.
- A record must not be reported as successful until all token writes and activation have succeeded.
- `http_code` represents the HTTP status for an individual record. It is separate from the overall gRPC status.
- Record-level failures must not stop other records from being processed, as long as the RPC deadline allows it.

### 8.4 Message Constants

Proposed constants:

- `MsgRecordsRequired`
- `MsgTooManyRecords`
- `MsgRecordDataRequired`
- `MsgUnknownColumn`
- `MsgInvalidRecordDataType`
- `MsgTokenCreationFailed`
- `MsgRecordCreationFailed`
- `MsgCleanupFailed`
- `MsgSchemaMismatch`

## 9. Testing

### 9.1 Validation Tests

- Valid records with supported data types.
- Invalid data types.
- Integer and float conversion.
- Explicit null values.
- Omitted optional columns.
- Empty record data.
- Unknown columns.
- Missing or invalid vault IDs.
- Missing or invalid table names.

### 9.2 Builder Tests

- UUID v4 record ID generation.
- UUID v4 token generation.
- Replacement token generation.
- Entity creation.
- Attempt ID generation.

### 9.3 DB Service Tests

- Successful record persistence.
- Successful token persistence.
- `CREATE_ONLY` behaviour.
- Record ID and token collisions.
- Ownership-checked cleanup.
- Cleanup failure.
- Conditional record activation.
- Schema version stored in the record.
- Non-active state after an incomplete insertion.

### 9.4 RecordService Tests

- Successful insertion.
- Token-only retry after collision.
- Three attempts total per collided key.
- Collision with successful cleanup.
- Collision with incomplete cleanup.
- Non-retryable database failures.
- Schema mismatch before activation.
- Multiple records with independent failures.
- Concurrent processing with 5 workers.
- Response ordering.
- RPC deadline exhaustion.
- Correct success and failure response fields.

