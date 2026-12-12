package frame

import (
	"context"
	"time"

	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// InfoSender sends chat and on-screen text to players.
type InfoSender interface {
	// BotSay sends a chat message as the bot.
	BotSay(msg string)
	// SayTo sends plain text to a player or target selector.
	SayTo(target string, msg string)
	// RawSayTo sends a Bedrock rawtext JSON message to a player or target selector.
	RawSayTo(target string, msg string)
	// ActionBarTo displays msg above the target's hotbar.
	ActionBarTo(target string, msg string)
	// TitleTo displays msg as the target's title.
	TitleTo(target string, msg string)
	// SubTitleTo displays subTitle beneath title for the target. The subtitle argument comes first.
	SubTitleTo(target string, subTitle string, title string)
}

// CommandResultFor represents a single command execution operation whose reply has type R.
// By default the command runs through the AI command channel; call UseNative before starting
// execution to switch to the strict-FIFO, rate-limited native CommandRequest channel.
// Context cancellation and timeout apply end-to-end across queueing and reply waiting.
type CommandResultFor[R any] interface {
	// UseNative switches this command to the rate-limited native CommandRequest channel and
	// returns the same result handle. Must be called before starting execution.
	UseNative() CommandResultFor[R]
	// SetContext sets the context for the operation and returns the same result handle.
	SetContext(ctx context.Context) CommandResultFor[R]
	// SetTimeout sets a deadline relative to now, using the current context as its parent.
	SetTimeout(timeout time.Duration) CommandResultFor[R]
	// AsyncGetResult starts the operation and calls callback with the value and error in a separate goroutine.
	AsyncGetResult(callback func(ret R, err error))
	// BlockGetResult starts the operation and waits for its value or an error.
	BlockGetResult() (ret R, err error)
	// RedirectResult sends the value and error to receiver. If block is true, it waits until the send
	// completes; otherwise it starts a goroutine.
	RedirectResult(receiver chan RedirectResultReceiver[R], block bool)
	// AsAsync returns a standard AsyncResult view of this command operation.
	AsAsync() AsyncResult[R]
}

// CommandResult is a command execution handle specialized for Bedrock CommandOutput replies.
type CommandResult = CommandResultFor[*packet.CommandOutput]

// AICommandOutputEvent represents a single translated output notification emitted by the
// NetEase server-side AI command system.
type AICommandOutputEvent struct {
	AIModel      string
	CommandLine  string
	GenerateType int64
	IsReExecute  bool
	IsLast       bool
	Message      string
}

// AICommandRawResponse holds the raw metadata extracted from the NetEase AI command PyRpc events.
type AICommandRawResponse struct {
	// ExecuteResult specifies whether the command was executed successfully.
	// If it is nil, it means the robot have no permission or the cheat is disabled.
	ExecuteResult *bool
	// Outputs contains the outputs (chinese characters) of the command execution.
	// Should not build system based on this field due if sendcommandfeedback is disabled,
	// the outputs will always be empty even if the command should have corresponding outputs.
	Outputs []AICommandOutputEvent
	// PreCheckError is not nil if ExecuteResult is nil, and this
	// string contains the reason why the command cannot be executed.
	PreCheckError *string
}

// AICommandResponseFor combines the standard command output R with the raw AI command PyRpc metadata.
type AICommandResponseFor[R any] struct {
	// StdResp is the standard command output. It is nil if the provided command have syntax error.
	// In addition, if RawResp.ExecuteResult == nil, then StdResp will also be nil.
	StdResp R
	// RawResp is the raw response that extracts from the PyRpc
	// response that sent by AI command system in the server-side.
	RawResp AICommandRawResponse
}

// AICommandResponse is an AI command full response specialized for Bedrock CommandOutput packets.
type AICommandResponse = AICommandResponseFor[*packet.CommandOutput]

// CmdSenderFor sends game commands. R is the output type for commands that request a reply.
type CmdSenderFor[R any] interface {
	// SendWOCmd sends a world-operator command executed at Overworld (0, 0, 0) without requesting output.
	SendWOCmd(cmd string)
	// SendWebSocketCmdOmitResponse sends a command with a WebSocket origin without requesting its result.
	SendWebSocketCmdOmitResponse(cmd string)
	// SendPlayerCmdOmitResponse sends a command with a player origin without requesting its result.
	SendPlayerCmdOmitResponse(cmd string)
	// SendAICommandOmitResponse sends a command through the AI command interface without requesting its
	// result.
	SendAICommandOmitResponse(cmd string)
	// SendWebSocketCmdNeedResponse returns an operation that sends a WebSocket-origin command and receives its
	// output. Call UseNative before starting to force the native CommandRequest channel.
	SendWebSocketCmdNeedResponse(cmd string) CommandResultFor[R]
	// SendPlayerCmdNeedResponse returns an operation that sends a player-origin command and receives its
	// output. Call UseNative before starting to force the native CommandRequest channel.
	SendPlayerCmdNeedResponse(cmd string) CommandResultFor[R]
	// SendAICommandNeedResponse returns an operation that sends an AI command and receives its output.
	SendAICommandNeedResponse(cmd string) AsyncResult[R]
	// SendAICommandNeedFullResponse returns an operation that sends an AI command and receives both the
	// standard command output and raw AI PyRpc metadata.
	SendAICommandNeedFullResponse(cmd string) AsyncResult[*AICommandResponseFor[R]]
}

// GameCtrl sends packets, commands and messages from the bot's connection.
type GameCtrl interface {
	InfoSender
	CmdSenderFor[*packet.CommandOutput]
	// SendPacket sends a gophertunnel client packet. The host logs conversion errors; use TrySendPacket to
	// handle them yourself.
	SendPacket(packet.Packet)
	// TrySendPacket converts a gophertunnel client packet and passes it to the host for sending. An error
	// means the packet was not sent; nil is not a server acknowledgement.
	TrySendPacket(packet.Packet) error
}

// CmdSender sends commands whose replies are Bedrock CommandOutput packets.
type CmdSender = CmdSenderFor[*packet.CommandOutput]
