package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
)

var rn = []byte{'\r', '\n'}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment the code below to pass the first stage
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go handler(conn)
	}

}

func handler(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		skip3rn(reader)
		response(conn, []byte("+PONG\r\n"))
	}
}

func skip3rn(r *bufio.Reader) {
	for range 3 {
		for {
			b, err := r.ReadBytes('\n')
			if err != nil && !errors.Is(err, io.EOF) {
				fmt.Println("error:", err)
			}
			// found rn
			if len(b) >= 2 && b[len(b)-2] == '\r' {
				break
			}
		}
	}
}

func response(w io.Writer, msg []byte) {
	sent := 0
	for sent < len(msg) {
		n, err := w.Write(msg[sent:])
		if err != nil {
			fmt.Println("Error while sending to conn", err.Error())
			continue
		}
		sent += n
	}
}
