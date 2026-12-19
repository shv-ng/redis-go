package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/cmd"
	"github.com/codecrafters-io/redis-starter-go/app/core"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Printf("Failed to start server:", err)
		os.Exit(1)
	}
}

func run() error {

	cfg := &core.Cfg{
		Host: "0.0.0.0",
		Port: "6379",

		MasterHost: "",
		MasterPort: "",

		MasterReplId:     core.GenId(),
		MasterReplOffset: 0,

		Role: core.MasterRole,
	}

	port := flag.String("port", "6379", "port to start server")
	replicaof := flag.String("replicaof", "", "set master addr")

	flag.Parse()

	if err := core.ValidatePort(*port); err != nil {
		return err
	}

	cfg.Port = *port

	if *replicaof != "" {
		if err := cfg.SetMaster(*replicaof); err != nil {
			return err
		}
	}

	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment the code below to pass the first stage
	l, err := net.Listen("tcp", cfg.Addr())
	if err != nil {
		return err
	}

	if cfg.MasterPort != "" {
		masterConn, err := net.DialTimeout("tcp", cfg.MasterAddr(), 5*time.Second)
		if err != nil {
			return fmt.Errorf("fail to connect master: %w", err)
		}
		defer masterConn.Close()

		w := bufio.NewWriter(masterConn)
		response(w, resp.ToArray([][]byte{[]byte("PING")}))

	}

	st := store.New()

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handler(conn, st, cfg)
	}
}

func handler(conn net.Conn, st *store.Store, cfg *core.Cfg) {
	defer conn.Close()

	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)

	c := core.New(st, cfg)

	for {
		v, err := resp.ParseValue(r)

		if errors.Is(err, io.EOF) {
			return
		}

		if err != nil {
			response(w, resp.ToError(err))
			return
		}
		response(w, cmd.Dispatch(c, v))
	}
}

func response(w *bufio.Writer, msg []byte) {
	w.Write(msg)
	if err := w.Flush(); err != nil {
		fmt.Println("Error: ", err)
	}
}
