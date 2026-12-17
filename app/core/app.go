package core

import (
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

type AppCtx struct {
	Cfg     *Cfg
	Store   *store.Store
	Queuing bool
	GotErr  bool
	Queue   []resp.Value
}

func New(st *store.Store, cfg *Cfg) *AppCtx {
	return &AppCtx{
		Store:   st,
		Queuing: false,
		Queue:   []resp.Value{},
		Cfg:     cfg,
		GotErr:  false,
	}
}
