package cmd

import (
	"github.com/codecrafters-io/redis-starter-go/app/core"
	"github.com/codecrafters-io/redis-starter-go/app/errs"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

func Incr(c *core.AppCtx, args ...resp.Value) ([]byte, error) {
	key := string(args[0].Str) // def be string

	n, err := c.Store.Incr(key)
	if err != nil {
		return nil, err
	}

	return resp.ToInt(n), nil
}

func Multi(c *core.AppCtx, _ ...resp.Value) ([]byte, error) {
	if c.Queuing {
		return nil, errs.ErrNotAllowInTransaction
	}

	c.Queuing = true
	return resp.ToSimpleString([]byte("OK")), nil
}

func Exec(c *core.AppCtx, _ ...resp.Value) ([]byte, error) {
	if !c.Queuing {
		return nil, errs.ErrWithoutMulti
	}

	queue, gotErr := c.Queue, c.GotErr

	resetTx(c)
	if gotErr {
		return nil, errs.ErrExecAbort
	}

	res := make([][]byte, 0, len(queue))

	for _, v := range queue {
		data := Dispatch(c, v)
		res = append(res, data)
	}

	return resp.ToArrayRaw(res), nil
}

func Discard(c *core.AppCtx, _ ...resp.Value) ([]byte, error) {
	if !c.Queuing {
		return nil, errs.ErrWithoutMulti
	}

	resetTx(c)

	return resp.ToSimpleString([]byte("OK")), nil
}

func resetTx(c *core.AppCtx) {
	c.Queuing = false
	c.GotErr = false
	c.Queue = nil
}
