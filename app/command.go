package main

import (
	"fmt"
	"strings"
)

func CommandResp(v Value) []byte {
	switch v.Kind {
	case ArrayKind:
		l := len(v.Array)
		s := string(v.Array[0].Str)

		cmd := strings.ToUpper(s)
		if cmd == "PING" {
			return Ping()
		}

		if cmd == "ECHO" {
			if l == 2 {
				return Echo(v.Array[1].Str)
			}

			return EncodeToError(
				fmt.Sprintf("wrong number of args for '%s' command", s), ErrError)
		}

		if l > 1 {
			return EncodeToError(
				fmt.Sprintf("unknown command '%s', with args: %q", s, JoinValue(v.Array[1:], []byte(" "))),
				ErrError)
		}

		return EncodeToError(fmt.Sprintf("unknown command '%s'", s), ErrError)
	}

	return EncodeToError("unhandled kind", ErrError)
}

func Echo(msg []byte) []byte {
	return EncodeToBulkString(msg)
}

func Ping() []byte {
	return EncodeToSimpleString([]byte("PONG"))
}
