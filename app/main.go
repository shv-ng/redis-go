package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"

	"github.com/codecrafters-io/redis-starter-go/app/cmd"
	"github.com/codecrafters-io/redis-starter-go/app/core"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/store"
)

func main() {

	port := flag.Int("port", 6379, "port to start server")
	flag.Parse()

	addr := fmt.Sprintf("0.0.0.0:%d", *port)

	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment the code below to pass the first stage
	l, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Printf("Failed to bind to port %d", *port)
		os.Exit(1)
	}

	st := store.New()

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handler(conn, st)
	}

}

func handler(conn net.Conn, st *store.Store) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)

	c := core.New(st)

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
