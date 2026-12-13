package cmd

import (
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func XAdd(st *store.Store, args ...resp.Value) []byte {
	key := string(args[0].Str) // def be string
	id := args[1].Str

	var keys []string
	var vals [][]byte

	for i := 2; i < len(args); i++ {
		if i%2 == 0 {
			keys = append(keys, string(args[i].Str))
		} else {
			vals = append(vals, args[i].Str)
		}
	}

	b, err := st.XAdd(key, id, keys, vals)
	if err!=nil{
		return resp.ToError(err)
	}
	return resp.ToBulkString(b)
}
