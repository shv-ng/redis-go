package core

import (
	"errors"
	"fmt"
)

var (
	ErrProtocol    = errors.New("protocol error")
	ErrWrongArgC   = errors.New("wrong number of arguments for command")
	ErrWrongType   = errors.New("wrong operation against a key holding different kind")
	ErrInvalidTime = errors.New("invalid expire time")
	ErrSyntaxError = errors.New("syntax error")
	ErrNonInt      = errors.New("value is not integer or out of range")
	ErrIdEqSmall   = errors.New("The ID specified is equal or smaller than the target stream top item")
	ErrIdZeroZero  = errors.New("ID specified must be greater than 0-0")
	ErrInvalidId   = errors.New("Invalid stream ID specified as stream command argument")
)

func ErrUnknownCmd(name string) error {
	return fmt.Errorf("unknown command '%s'", name)
}
