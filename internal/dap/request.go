package dap

type Request struct {
	Seq       int            `json:"seq"`
	Type      string         `json:"type"`
	Command   string         `json:"command"`
	Arguments map[string]any `json:"arguments"`
}

const (
	TypeRequest       string = "request"
	CommandInitialize string = "initialize"
)

const initialSeq int = -1

func InitializeDapRequest(clientId string) Request {
	return Request{
		Seq:     initialSeq,
		Type:    TypeRequest,
		Command: CommandInitialize,
		Arguments: map[string]any{
			"clientID":        clientId,
			"adapterID":       "lldb-dap",
			"linesStartAt1":   true,
			"columnsStartAt1": true,
			"pathFormat":      "path",
		},
	}
}

func LaunchRequest(program, cwd string) Request {
	return Request{
		Seq:     initialSeq,
		Type:    TypeRequest,
		Command: "launch",
		Arguments: map[string]any{
			"program":     program,
			"cwd":         cwd,
			"stopOnEntry": false,
		},
	}
}
