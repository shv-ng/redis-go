package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Command struct {
	Name string
	ArgC int
	Func func(*Store, ...Value) []byte
}

var (
	commands = map[string]Command{
		"PING": {
			Name: "PING",
			ArgC: 1,
			Func: Ping,
		},
		"ECHO": {
			Name: "ECHO",
			ArgC: 2,
			Func: Echo,
		},
		"GET": {
			Name: "GET",
			ArgC: 2,
			Func: Get,
		},
		"SET": {
			Name: "SET",
			ArgC: 3,
			Func: Set,
		},
	}
)

func Dispatch(v Value, st *Store) []byte {
	switch v.Kind {
	case ArrayKind:
		l := len(v.Array)
		if l == 0 {
			return EncodeNullBulkString()
		}

		if v.Array[0].Kind != StrKind {
			return EncodeToError("unknown command", ErrError)
		}

		rawName := string(v.Array[0].Str)
		name := strings.ToUpper(rawName)

		cmd, ok := commands[name]
		if !ok {
			return EncodeToError(fmt.Sprintf("unknown command '%s'", rawName), ErrError)
		}

		if cmd.ArgC != l {
			return EncodeToError(
				fmt.Sprintf("wrong number of args for '%s' command", name), ErrError)
		}

		if cmd.ArgC == 1 {
			return cmd.Func(st)
		}

		return cmd.Func(st, v.Array[1:]...)
	}

	return EncodeToError("unhandled kind", ErrError)
}

func Ping(_ *Store, _ ...Value) []byte {
	return EncodeToSimpleString([]byte("PONG"))
}

func Echo(_ *Store, vals ...Value) []byte {
	v := vals[0]
	if v.Kind == StrKind {
		return EncodeToBulkString(v.Str)
	}
	if v.Kind == IntKind {
		return EncodeToBulkString([]byte(strconv.Itoa(int(v.Int))))
	}
	return EncodeNullBulkString()
}

func Get(st *Store, vals ...Value) []byte {
	key := string(vals[0].Str) // def be string
	val, ok := st.Get(key)
	if !ok {
		return EncodeNullBulkString()
	}

	if val.Kind == StrKind {
		return EncodeToBulkString(val.Str)
	}

	if val.Kind == IntKind {
		return EncodeToBulkString([]byte(strconv.Itoa(int(val.Int))))
	}

	return EncodeToError("protocal error", ErrError)
}

func Set(st *Store, vals ...Value) []byte {
	key := string(vals[0].Str) // def be string

	if vals[1].Kind == StrKind || vals[1].Kind == IntKind {
		st.Set(key, vals[1])
		return EncodeToSimpleString([]byte("OK"))
	}

	return EncodeToError("protocal error", ErrError)
}
