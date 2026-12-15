package cmd

import (
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func Incr(st *store.Store, args ...resp.Value) ([]byte, error) {
	key := string(args[0].Str) // def be string

	n, err := st.Incr(key)
	if err != nil {
		return nil, err
	}

	return resp.ToInt(n), nil
}
