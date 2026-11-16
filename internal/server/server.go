// Package server handles HTTP/1.x requests over TCP.
package server

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"time"
)

// Serve starts a goroutine per connection and returns the first accept error.
func Serve(listener net.Listener) error {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		go serveConnection(conn)
	}
}

const greeting = "Hello, world!\n"

func serveConnection(conn net.Conn) {
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return
	}
	reader := bufio.NewReader(io.LimitReader(conn, 32<<10))
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		if line == "\r\n" {
			break
		}
	}
	fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(greeting), greeting)
}
