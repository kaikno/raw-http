// Package server handles HTTP/1.x requests over TCP.
package server

import (
	"bufio"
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

func serveConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReaderSize(conn, maxLineBytes)
	writer := bufio.NewWriter(conn)
	for {
		if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
			return
		}
		if _, err := reader.Peek(1); err != nil {
			return
		}
		if !exchange(reader, writer) {
			return
		}
	}
}

func exchange(reader *bufio.Reader, writer *bufio.Writer) bool {
	req, err := readRequest(reader)
	if err != nil {
		writeError(writer, err)
		return false
	}
	reply := respond(req)
	return reply.write(writer, req) == nil && req.keepAlive()
}
