package cmd

import (
	"github.com/codecrafters-io/redis-starter-go/app/encode"
	"github.com/codecrafters-io/redis-starter-go/app/parser"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func Ping(_ *store.Store, _ ...parser.Value) []byte {
	return encode.ToSimpleString([]byte("PONG"))
}
