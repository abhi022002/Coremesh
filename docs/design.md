# Identity

### Each vault has a unique resource name in the format vaults/{vault_id}.
### server assigns vault_id when calling CreateVault
### The vault_id must be non-empty and unique
### The server validates the ID before creating the vault
### The resource name follows the format vaults/{vault_id}.

# Fields

| Field | Behavior |
|-------|-----------|
| name | Immutable |
| display_name | Editable |
| Create_time | Output only |

### vault contains unique name which can't be edited and , display_name  and also a table which can be edited and Create_time which is the time stamp server assigns it when vault was created


# ERor

## For Create Vault 
| Status code | Condition |
|-------------|------------|
| INVALID_ARGUMENT | Vault ID or display_name is invalid |
| ALREADY_EXISTS | A vault with that Vault ID already exist |
| INTERNAL | Unexpected server-side error |
| UNAVAILABLE | Service is temporarily unavailable |
## For Get VAult
| Status code | Condition |
|-------------|------------|
| INVALID_ARGUMENT | Vault ID  is invalid |
| NOT_FOUND | A vault with that Vault ID already exist |
| INTERNAL | Unexpected server-side error |
| UNAVAILABLE | Service is temporarily unavailable |
## For Delete Vault
| Status code | Condition |
|-------------|------------|
| INVALID_ARGUMENT | Vault ID or display_name is invalid |
| ALREADY_EXISTS | A vault with that Vault ID already exist |
| FAILED_PRECONDITION | Vault contains tables or data and cannot be deleted. |
| INTERNAL | Unexpected server-side error |
| UNAVAILABLE | Service is temporarily unavailable |


# Delete
 ### A vault can only be deleted when it is empty,If a vault contains tables or data, deletion returns FAILED_PRECONDITION.
# Retries
 ### If the vault chose by the clint succeeds but rhe response is lost due to timeout, client sends the same req again
 ### If a vault with that ID and the same details already exists, the server returns the existing vault instead of creating another one.
 ### If the same ID is used with different details, the server returns ALREADY_EXISTS.
# Room to Grow
 ### UpdateVault: We can add an RPC to change editable fields like display_name, without changing the vault's identity.
 ### ListVaults: We can add an RPC to retrieve all vaults.
