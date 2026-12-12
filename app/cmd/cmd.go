package cmd

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/app/encode"
	"github.com/codecrafters-io/redis-starter-go/app/parser"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

type Command struct {
	Name string
	ArgC int
	Func func(*store.Store, ...parser.Value) []byte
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
			ArgC: -3,
			Func: Set,
		},
		"RPUSH": {
			Name: "RPUSH",
			ArgC: -3,
			Func: RPush,
		},
		"LPUSH": {
			Name: "LPUSH",
			ArgC: -3,
			Func: LPush,
		},
		"LRANGE": {
			Name: "LRANGE",
			ArgC: 4,
			Func: LRange,
		},
	}
)

func Dispatch(v parser.Value, st *store.Store) []byte {
	switch v.Kind {
	case parser.ArrayKind:
		l := len(v.Array)
		if l == 0 {
			return encode.NullBulkString()
		}

		if v.Array[0].Kind != parser.StrKind {
			return encode.ToError("unknown command", encode.Err)
		}

		rawName := string(v.Array[0].Str)
		name := strings.ToUpper(rawName)

		cmd, ok := commands[name]
		if !ok {
			return encode.ToError(fmt.Sprintf("unknown command '%s'", rawName), encode.Err)
		}

		if (cmd.ArgC > 0 && cmd.ArgC != l) || (cmd.ArgC < 0 && -l > cmd.ArgC) {
			return encode.ToError(
				fmt.Sprintf("wrong number of args for '%s' command", name), encode.Err)
		}

		if l == 1 {
			return cmd.Func(st)
		}

		return cmd.Func(st, v.Array[1:]...)
	}

	return encode.ToError("unhandled kind", encode.Err)
}



