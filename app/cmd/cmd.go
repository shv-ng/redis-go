package cmd

import (
	"strings"

	"github.com/codecrafters-io/redis-starter-go/app/core"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

type Command struct {
	Name string
	ArgC int
	Func func(*store.Store, ...resp.Value) []byte
}

var (
	commands = map[string]Command{
		// server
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
		// string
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
		// list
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
		"LLEN": {
			Name: "LLEN",
			ArgC: 2,
			Func: LLen,
		},
		"LPOP": {
			Name: "LPOP",
			ArgC: -2,
			Func: LPop,
		},
		"BLPOP": {
			Name: "BLPOP",
			ArgC: -3,
			Func: BLPop,
		},
		"TYPE": {
			Name: "TYPE",
			ArgC: 2,
			Func: Type,
		},

		// stream
		"XADD": {
			Name: "XADD",
			ArgC: -5,
			Func: XAdd,
		},
	}
)

func Dispatch(v resp.Value, st *store.Store) []byte {
	switch v.Kind {
	case resp.ArrayKind:
		l := len(v.Array)
		if l == 0 {
			return resp.NullBulkString()
		}

		if v.Array[0].Kind != resp.StrKind {
			return resp.ToError(core.ErrProtocol)
		}

		rawName := string(v.Array[0].Str)
		name := strings.ToUpper(rawName)

		cmd, ok := commands[name]
		if !ok {
			return resp.ToError(core.ErrUnknownCmd(rawName))
		}

		if (cmd.ArgC > 0 && cmd.ArgC != l) || (cmd.ArgC < 0 && -l > cmd.ArgC) {
			return resp.ToError(core.ErrWrongArgC)
		}

		if l == 1 {
			return cmd.Func(st)
		}

		return cmd.Func(st, v.Array[1:]...)
	}

	return resp.ToError(core.ErrProtocol)
}
