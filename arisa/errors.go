package arisa

import "errors"

var (
	ErrNoClient         = errors.New("arisa: client is not initialized")
	ErrNilChannel       = errors.New("arisa: channel is nil")
	ErrNilChat          = errors.New("arisa: chat context is nil")
	ErrChannelNoClient  = errors.New("arisa: channel is not bound to a client")
	ErrInvalidChannelID = errors.New("arisa: invalid channel id 0")
	ErrEmptyTarget      = errors.New("arisa: channel target is empty")
	ErrChannelNotFound  = errors.New("arisa: channel not found")
)
