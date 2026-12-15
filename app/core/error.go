package core

import (
	"errors"
)

var (
	ErrProtocol    = errors.New("protocol error")
	ErrWrongArgC   = errors.New("wrong number of arguments for command")
	ErrWrongType   = errors.New("wrong operation against a key holding different kind")
	ErrInvalidTime = errors.New("invalid expire time")
	ErrSyntaxError = errors.New("syntax error")
	ErrNonInt      = errors.New("value is not an integer or out of range")

	// name
	ErrUnknownCmd = errors.New("unknown command '%s'")
)
