package errors

// Validation messages
const (
	MsgVaultNameRequired  = "vault name is required"
	MsgTableNameRequired  = "table name is required"
	MsgInvalidTableName   = "table name %q can only contain letters, digits and _"
	MsgColumnsRequired    = "at least one column is required"
	MsgColumnNameRequired = "column name is required"
	MsgInvalidColumnName  = "column name %q can only contain letters, digits and _"
	MsgInvalidDataType    = "column %q has unknown data type %q, allowed: string, int, float, bool"
	MsgDuplicateColumn    = "duplicate column name %q"
	MsgMissingID          = "%s id is missing"
	MsgDuplicateColumnID  = "duplicate column id %q"
	MsgInvalidVersion     = "new vault must have version 1, got %d"
	MsgInvalidCreateTime  = "create_time must be set"
)

// Service messages
const (
	MsgCreateVaultFailed = "failed to create vault"
)
