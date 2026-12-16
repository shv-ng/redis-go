package core

import (
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

type AppCtx struct {
	Store   *store.Store
	Queuing bool
	GotErr  bool
	Queue   []resp.Value
}

func New(st *store.Store) *AppCtx {
	return &AppCtx{
		Store:   st,
		Queuing: false,
		Queue:   []resp.Value{},
	}
}
