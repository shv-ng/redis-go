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

	if c.GotErr {
		c.Queuing = false
		c.GotErr = false
		clear(c.Queue)
		return nil, errs.ErrExecAbort
	}

	c.Queuing = false
	c.GotErr = false

	res := [][]byte{}

	for _, v := range c.Queue {
		data := Dispatch(c, v)
		res = append(res, data)
	}

	clear(c.Queue)

	return resp.ToArrayRaw(res), nil
}

func Discard(c *core.AppCtx, _ ...resp.Value) ([]byte, error) {
	if !c.Queuing {
		return nil, errs.ErrWithoutMulti
	}

	c.Queuing = false
	c.GotErr = false
	clear(c.Queue)

	return resp.ToSimpleString([]byte("OK")), nil
}
