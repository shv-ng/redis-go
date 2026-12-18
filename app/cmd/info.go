package cmd

import (
	"fmt"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/app/core"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

func replication(c *core.AppCtx) []byte {
	buf := []byte{}
	data := []string{"# Replication"}

	data = append(data, fmt.Sprintf("role:%s", c.Cfg.Role))
	data = append(data, fmt.Sprintf("master_replid:%s", c.Cfg.MasterReplId))
	data = append(data, fmt.Sprintf("master_repl_offset:%d", c.Cfg.MasterReplOffset))

	for _, d := range data {
		b := []byte(d + "\r\n")
		buf = append(buf, b...)
	}

	return buf
}

var infoSec map[string]func(*core.AppCtx) []byte = map[string]func(*core.AppCtx) []byte{
	"REPLICATION": replication,
}

func Info(c *core.AppCtx, args ...resp.Value) ([]byte, error) {
	found := map[string]bool{}

	for _, a := range args {
		s := string(a.Str)
		ss := strings.ToUpper(s)
		if _, ok := infoSec[ss]; ok {
			found[ss] = true
		}
	}

	buf := []byte{}
	for k, fn := range infoSec {
		if _, ok := found[k]; !ok && len(args) != 0 {
			continue
		}
		if len(buf) != 0 {
			buf = append(buf, []byte("\n")...)
		}
		buf = append(buf, fn(c)...)
	}

	return resp.ToBulkString(buf), nil
}
