package pkg

// Machine-readable error codes returned to the caller.
const (
	CodeValidationError = "VALIDATION_ERROR"
	CodeBadRequest      = "BAD_REQUEST"
	CodeNotFound        = "NOT_FOUND"
	CodeConflict        = "CONFLICT"
	CodeInternalError   = "INTERNAL_ERROR"
)

const (
	MsgValidationError = "The request failed validation."
	MsgInvalidRequest  = "The request could not be understood."
	MsgNotFound        = "The requested resource was not found."
	MsgConflict        = "The request conflicts with the current state."
	MsgInternalError   = "Something went wrong on our side."
	MsgItemNotFound    = "Item not found."
	MsgItemExists      = "An item with this name already exists."
	MsgItemCreated     = "Item created."
	MsgItemFetched     = "Item fetched."
	MsgItemListed      = "Items listed."
)
