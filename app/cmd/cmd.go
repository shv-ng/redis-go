package cmd

import (
	"strings"

	"github.com/codecrafters-io/redis-starter-go/app/core"
	"github.com/codecrafters-io/redis-starter-go/app/errs"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type HandleFunc func(*core.AppCtx, ...resp.Value) ([]byte, error)

type Command struct {
	Name string
	ArgC int
	Func HandleFunc
}

func getCmds() map[string]Command {
	return map[string]Command{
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

		// transactions
		"INCR": {
			Name: "INCR",
			ArgC: 2,
			Func: Incr,
		},
		"MULTI": {
			Name: "MULTI",
			ArgC: 1,
			Func: Multi,
		},
		"EXEC": {
			Name: "EXEC",
			ArgC: 1,
			Func: Exec,
		},
		"DISCARD": {
			Name: "DISCARD",
			ArgC: 1,
			Func: Discard,
		},
	}
}

func Dispatch(c *core.AppCtx, v resp.Value) []byte {
	var commands map[string]Command = getCmds()

	switch v.Kind {

	case resp.ArrayKind:
		l := len(v.Array)
		if l == 0 {
			return resp.NullBulkString()
		}

		if v.Array[0].Kind != resp.StrKind {
			if c.Queuing {
				c.GotErr = true
			}

			return resp.ToError(errs.ErrProtocol)
		}

		rawName := string(v.Array[0].Str)
		name := strings.ToUpper(rawName)

		cmd, ok := commands[name]
		if !ok {
			if c.Queuing {
				c.GotErr = true
			}
			return resp.ToError(errs.ErrUnknownCmd, rawName)
		}

		if (cmd.ArgC > 0 && cmd.ArgC != l) || (cmd.ArgC < 0 && -l > cmd.ArgC) {
			if c.Queuing {
				c.GotErr = true
			}
			return resp.ToError(errs.ErrWrongArgC, cmd.Name)
		}

		if c.Queuing && name != "EXEC" && name != "MULTI" && name != "DISCARD" {
			c.Queue = append(c.Queue, v)
			return resp.ToSimpleString([]byte("QUEUED"))
		}

		if l == 1 {
			data, err := cmd.Func(c)
			if err != nil {
				return resp.ToError(err, cmd.Name)
			}
			return data
		}

		data, err := cmd.Func(c, v.Array[1:]...)
		if err != nil {
			return resp.ToError(err, cmd.Name)
		}
		return data
	}

	return resp.ToError(errs.ErrProtocol)
}
