package command

type RequestPayload[T any] struct {
	CmdletInput RequestPayloadCmdletInput[T] `json:"CmdletInput"`
}

type RequestPayloadCmdletInput[T any] struct {
	CmdletName string `json:"CmdletName"`
	Parameters T      `json:"Parameters,omitzero"`
}
