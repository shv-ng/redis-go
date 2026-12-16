package errs

import (
	"errors"
)

var (
	ErrProtocol         = errors.New("protocol error")
	ErrWrongArgC        = errors.New("wrong number of arguments for command")
	ErrWrongType        = errors.New("wrong operation against a key holding different kind")
	ErrInvalidTime      = errors.New("invalid expire time")
	ErrSyntaxError      = errors.New("syntax error")
	ErrNonInt           = errors.New("value is not an integer or out of range")
	ErrExecAbort        = errors.New("Transaction discarded because of previous errors.")
	ErrExecWithoutMulti = errors.New("EXEC without MULTI")

	// name
	ErrUnknownCmd            = errors.New("unknown command '%s'")
	ErrNotAllowInTransaction = errors.New("Command '%s' not allowed inside a transaction")
)
