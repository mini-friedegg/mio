package arisa

import (
	"errors"
	"fmt"
)

var (
	ErrNoClient         = errors.New("client is not initialized")
	ErrNilChannel       = errors.New("channel is nil")
	ErrNilChat          = errors.New("chat context is nil")
	ErrChannelNoClient  = errors.New("channel is not bound to a client")
	ErrInvalidChannelID = errors.New("invalid channel id 0")
	ErrEmptyTarget      = errors.New("channel target is empty")
	ErrChannelNotFound  = errors.New("channel not found")
	ErrNoMedia          = errors.New("no media to send")
)

type PanicError struct {
	Where string
	Value any
	Stack []byte
}

func (e *PanicError) Error() string {
	if e == nil {
		return "arisa: panic"
	}
	return fmt.Sprintf("arisa: panic in %s: %v", e.Where, e.Value)
}

func isPanicError(err error) bool {
	var target *PanicError
	return errors.As(err, &target)
}
