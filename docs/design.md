# Coremesh – Vault Schema API Design

## 1. Overview

Coremesh is a data vault system. The Schema API acts as the control plane for creating and managing vault resources through gRPC and HTTP APIs.

## 2. Scope

The API supports five operations:

- `CreateVault`
- `GetVault`
- `DeleteVault`
- `UpdateVault`
- `ListVaults`

The current implementation uses in-memory storage. Aerospike client initialization and dependency injection are implemented, but persistent Vault storage is future work.

## 3. Vault Resource

Each vault has a unique resource name:

`vaults/{vault_id}`

| Field | Description |
|---|---|
| `vault_id` | Server-generated unique identifier |
| `name` | Immutable resource name |
| `display_name` | Editable human-readable name |
| `table` | Associated table |
| `columns` | Column definitions |
| `create_time` | Server-assigned creation timestamp |

## 4. API Operations

| RPC | Purpose |
|---|---|
| `CreateVault` | Creates a vault and generates its ID |
| `GetVault` | Retrieves a vault using its ID |
| `DeleteVault` | Deletes an existing empty vault |
| `UpdateVault` | Updates editable fields using a field mask |
| `ListVaults` | Lists vaults with pagination |

`ListVaults` supports a default page size of 10 and a maximum of 100.

## 5. HTTP Endpoints

| Method | Endpoint | Operation |
|---|---|---|
| POST | `/v1/vaults` | CreateVault |
| GET | `/v1/vaults/{vault_id}` | GetVault |
| GET | `/v1/vaults` | ListVaults |
| PATCH | `/v1/vaults/{vault.vault_id}` | UpdateVault |
| DELETE | `/v1/vaults/{vault_id}` | DeleteVault |

HTTP requests are translated into gRPC calls using gRPC-Gateway.

## 6. Error Handling

The API uses standard gRPC status codes:

- `INVALID_ARGUMENT`: Invalid request or parameters.
- `ALREADY_EXISTS`: Duplicate vault.
- `NOT_FOUND`: Vault does not exist.
- `FAILED_PRECONDITION`: Vault cannot be deleted or updated due to resource constraints.
- `INTERNAL`: Unexpected server error.
- `UNAVAILABLE`: Service temporarily unavailable.

## 7. Storage and Health Checks

- Aerospike runs locally through Docker Compose.
- Configuration is loaded from embedded YAML and environment variables.
- The Aerospike client is initialized during application startup and injected into VaultService.
- The gRPC health service reports `SERVING` when Aerospike is connected and `NOT_SERVING` otherwise.
- HTTP and gRPC servers support graceful shutdown, followed by closing the Aerospike client.

## 8. Future Work

- Implement persistent Vault storage using Aerospike.
- Add reliable idempotency-key support for safe retries.
- Extend filtering and pagination.
- Add further schema validation and access control.

## 9. Conclusion

The Vault Schema API provides resource creation, retrieval, deletion, updating, and listing through gRPC and HTTP. The current implementation establishes the application infrastructure and Aerospike integration while retaining in-memory Vault storage until persistent database operations are introduced.