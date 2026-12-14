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
	ErrInvalidId   = errors.New("Invalid stream ID specified as stream command argument")
)

func ErrUnknownCmd(name string) error {
	return fmt.Errorf("unknown command '%s'", name)
}

func ErrIdZeroZero(name string) error {
	return fmt.Errorf("The ID specified in %s must be greater than 0-0", name)
}

func ErrIdEqSmall(name string) error {
	return fmt.Errorf("The ID specified in %s is equal or smaller than the target stream top item", name)
}
