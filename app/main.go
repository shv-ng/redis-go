package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment the code below to pass the first stage
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	st := NewStore()

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handler(conn, st)
	}

}

func handler(conn net.Conn, st *Store) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)

	for {
		v, err := ParseValue(r)

		if errors.Is(err, io.EOF) {
			return
		}

		if err != nil {
			response(w, EncodeToError(err.Error(), ErrError))
			return
		}

		response(w, Dispatch(v, st))
	}
}

func response(w *bufio.Writer, msg []byte) {
	w.Write(msg)
	if err := w.Flush(); err != nil {
		fmt.Println("Error: ", err)
	}
}
