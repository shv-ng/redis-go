package core

import (
	"fmt"
	"math/rand/v2"
	"net/netip"
	"strconv"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/app/errs"
)

type Role string

const (
	MasterRole Role = "master"
	SlaveRole  Role = "slave"
)

type Cfg struct {
	Host string
	Port string

	MasterHost string
	MasterPort string

	MasterReplId     string
	MasterReplOffset int

	Role Role
}

func (c *Cfg) Addr() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

func (c *Cfg) MasterAddr() string {
	return fmt.Sprintf("%s:%s", c.MasterHost, c.MasterPort)
}

func (c *Cfg) SetMaster(addr string) error {
	out := strings.Split(addr, " ")
	if len(out) != 2 {
		return errs.ErrWrongArgC
	}

	host, port := out[0], out[1]
	if err := ValidatePort(port); err != nil {
		return err
	}

	if err := ValidateHost(host); err != nil {
		return err
	}

	c.MasterHost = host
	c.MasterPort = port
	c.Role = SlaveRole

	return nil
}

func ValidatePort(port string) error {
	n, err := strconv.Atoi(port)
	if err != nil {
		return errs.ErrInvalidPort
	}

	if 1024 <= n && n <= 49151 {
		return nil
	}

	return errs.ErrInvalidPort
}

func ValidateHost(host string) error {
	host = strings.ToLower(host)
	if host == "localhost" {
		return nil
	}
	_, err := netip.ParseAddr(host)
	if err != nil {
		return errs.ErrInvalidHost
	}
	return nil
}

func GenId() string {
	chr := "abcdefghijklmnopqrstuvwxyz0123456789"
	id := make([]byte, 40)
	for i := range 40 {
		c := rand.N(len(chr))
		id[i] = chr[c]
	}

	return string(id)
}
