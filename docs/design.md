# Coremesh – Vault Schema API Design Document

## 1. Overview

Coremesh is a data vault system that provides APIs to create and manage vaults. The Schema API acts as the control plane, allowing administrators to define and manage vault resources.

This document describes the design and expected behavior of the Vault Schema API, including resource identity, fields, RPC operations, error handling, deletion rules, and future extensions.

## 2. Scope

The initial implementation supports three RPC operations:

- `CreateVault`
- `GetVault`
- `DeleteVault`

The service will initially use an in-memory Go map for storing vault information. Database persistence can be introduced in a later phase without changing the API contract.

## 3. Vault Resource Design

### 3.1 Resource Identity

Each vault has a unique resource name in the following format:

`vaults/{vault_id}`

Example:

`vaults/550e8400-e29b-41d4-a716-446655440000`

Requirements:

- The server generates the `vault_id` during `CreateVault`.
- The generated ID must be non-empty and unique.
- The resource name is constructed using the generated ID.
- The vault ID remains unchanged throughout the resource's lifetime.

### 3.2 Vault Fields

| Field | Description | Behavior |
|---|---|---|
| `name` | Unique resource name, such as `vaults/{vault_id}` | Immutable |
| `display_name` | Human-readable vault name | Editable |
| `table` | Table associated with the vault | Editable |
| `create_time` | Time when the vault was created | Output only |

**Field behavior:**

- `name` identifies the vault and cannot be modified after creation.
- `display_name` can be changed in future update operations.
- `table` can be modified according to the schema API's requirements.
- `create_time` is assigned by the server and cannot be supplied or modified by clients.

## 4. API Operations

### 4.1 CreateVault

**Purpose:** Creates a new vault resource.

**Request fields:**
- `display_name`
- `table`

**Server responsibilities:**

1. Validate the request fields.
2. Generate a unique vault ID.
3. Construct the resource name using `vaults/{vault_id}`.
4. Assign the creation timestamp.
5. Store the vault.
6. Return the created vault resource.

**Response:**

Returns the created vault, including its resource name, display name, table information, and creation timestamp.

### 4.2 GetVault

**Purpose:** Retrieves an existing vault.

**Request:**
- `name`: The resource name of the vault.

**Server responsibilities:**

1. Validate the resource name format.
2. Extract the vault ID.
3. Search for the corresponding vault.
4. Return the vault if it exists.

**Response:**

Returns the requested vault resource.

### 4.3 DeleteVault

**Purpose:** Deletes an existing vault.

**Request:**
- `name`: The resource name of the vault.

**Server responsibilities:**

1. Validate the resource name.
2. Check whether the vault exists.
3. Verify that the vault is empty.
4. Delete the vault if it contains no tables or data.
5. Return a successful deletion response.

A vault containing tables or data cannot be deleted.

## 5. Error Handling

The API uses standard gRPC status codes to communicate failures.

### 5.1 CreateVault

| Status code | Condition |
|---|---|
| `INVALID_ARGUMENT` | Required fields are missing or invalid |
| `ALREADY_EXISTS` | A vault with the same identity already exists |
| `INTERNAL` | Unexpected server-side error |
| `UNAVAILABLE` | Service is temporarily unavailable |

### 5.2 GetVault

| Status code | Condition |
|---|---|
| `INVALID_ARGUMENT` | Vault resource name or ID is invalid |
| `NOT_FOUND` | Requested vault does not exist |
| `INTERNAL` | Unexpected server-side error |
| `UNAVAILABLE` | Service is temporarily unavailable |

### 5.3 DeleteVault

| Status code | Condition |
|---|---|
| `INVALID_ARGUMENT` | Vault resource name or ID is invalid |
| `NOT_FOUND` | Requested vault does not exist |
| `FAILED_PRECONDITION` | Vault contains tables or data and cannot be deleted |
| `INTERNAL` | Unexpected server-side error |
| `UNAVAILABLE` | Service is temporarily unavailable |

## 6. Deletion Rules

A vault can only be deleted when it is empty.

- If the vault does not exist, return `NOT_FOUND`.
- If the vault contains tables or data, return `FAILED_PRECONDITION`.
- If the vault exists and is empty, delete it successfully.

These rules prevent accidental deletion of resources containing data.

## 7. Retry and Idempotency Behavior

The API should support safe retries when a client does not receive a response because of a network timeout.

For example:

1. The client sends a `CreateVault` request.
2. The server successfully creates the vault.
3. The response is lost due to a timeout.
4. The client retries the same request.
5. The server should avoid creating a duplicate vault.

**Important design consideration:** Since the server assigns the vault ID, the client cannot retry using that ID unless it received it previously. To support reliable retries, the API should use a client-provided idempotency key or request identifier.

Expected behavior:

- Same idempotency key and same request details: return the previously created vault.
- Same idempotency key with different request details: return `ALREADY_EXISTS` or another documented conflict status.
- New idempotency key: create a new vault.

## 8. Future Extensions

The API can be extended without changing the identity of existing vault resources.

### 8.1 UpdateVault

Allows clients to modify editable fields such as:

- `display_name`
- `table`

The immutable resource name and output-only creation timestamp cannot be changed.

### 8.2 ListVaults

Allows clients to retrieve all existing vault resources.

Future support may include pagination and filtering.


## 9. Conclusion

The Vault Schema API provides the foundation for managing vault resources in Coremesh. It establishes consistent resource identity, immutable and editable fields, server-controlled timestamps, validation rules, and standardized error handling.

The initial implementation uses in-memory storage while keeping the API contract suitable for future database integration and additional RPC operations.