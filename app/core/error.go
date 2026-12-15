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
	ErrNonInt      = errors.New("value is not integer or out of range")
	ErrInvalidId   = errors.New("Invalid stream ID specified as stream command argument")

	// name
	ErrUnknownCmd = errors.New("unknown command '%s'")
	// name
	ErrIdZeroZero = errors.New("The ID specified in %s must be greater than 0-0")
	// name
	ErrIdEqSmall = errors.New("The ID specified in %s is equal or smaller than the target stream top item")
)
