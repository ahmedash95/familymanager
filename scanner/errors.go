package scanner

import "errors"

// Code says what went wrong in a way the scan dialog can act on.
type Code string

const (
	NotConfigured  Code = "not_configured"
	Unreachable    Code = "unreachable"
	NotScanner     Code = "not_scanner"
	Busy           Code = "busy"
	FeederEmpty    Code = "feeder_empty"
	PaperJam       Code = "paper_jam"
	CoverOpen      Code = "cover_open"
	NeedsAttention Code = "needs_attention"
	Rejected       Code = "rejected"
	ConnectionLost Code = "connection_lost"
	Interrupted    Code = "interrupted"
	Failed         Code = "failed"
)

var messages = map[Code]string{
	NotConfigured:  "No printer is set up yet. Enter its address to start scanning.",
	Unreachable:    "Can't reach the printer. Check that it is turned on and connected to Wi-Fi.",
	NotScanner:     "No scanner found at this address. Check the printer's IP address.",
	Busy:           "The printer is busy. Wait for it to finish, then retry.",
	FeederEmpty:    "Load paper in the feeder, or use the flatbed instead.",
	PaperJam:       "Paper is jammed in the feeder. Clear it, close the cover, then retry.",
	CoverOpen:      "The feeder cover is open. Close it, then retry.",
	NeedsAttention: "The printer needs attention. Check its display or lights, then retry.",
	Rejected:       "The printer refused this scan. Try another source or resolution.",
	ConnectionLost: "The connection to the printer was lost during the scan.",
	Interrupted:    "The scan was interrupted because the app restarted.",
	Failed:         "Something went wrong while handling the scan. Try again.",
}

func (c Code) Message() string {
	return messages[c]
}

type Error struct {
	Code Code
	Err  error
}

func (e *Error) Error() string {
	if e.Err != nil {
		return string(e.Code) + ": " + e.Err.Error()
	}
	return string(e.Code)
}

func (e *Error) Unwrap() error { return e.Err }

func CodeOf(err error) Code {
	if err == nil {
		return ""
	}
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Code
	}
	return Failed
}
