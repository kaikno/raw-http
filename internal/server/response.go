package server

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/kaikno/raw-http/internal/gzip"
)

const greeting = "Hello, world!\n"

type response struct {
	status      string
	contentType string
	body        []byte
	allow       string
	encoding    string
}

func respond(req request) response {
	reply := route(req)
	switch selectEncoding(req.headers.list("accept-encoding")) {
	case "gzip":
		reply.body = gzip.Encode(reply.body)
		reply.encoding = "gzip"
	case "":
		return response{status: "406 Not Acceptable"}
	}
	return reply
}

func route(req request) response {
	switch req.path {
	case "/":
		if req.method != "GET" && req.method != "HEAD" {
			return methodNotAllowed("GET, HEAD")
		}
		return response{status: "200 OK", contentType: "text/plain; charset=utf-8", body: []byte(greeting)}
	case "/echo":
		if req.method != "POST" {
			return methodNotAllowed("POST")
		}
		return response{status: "200 OK", contentType: "application/octet-stream", body: req.body}
	default:
		return response{status: "404 Not Found"}
	}
}

func methodNotAllowed(allow string) response {
	return response{status: "405 Method Not Allowed", allow: allow}
}

func (res response) write(w *bufio.Writer, req request) error {
	fmt.Fprintf(w, "%s %s\r\n", req.version, res.status)
	res.writeHeaders(w)
	if req.keepAlive() {
		fmt.Fprint(w, "Connection: keep-alive\r\n\r\n")
	} else {
		fmt.Fprint(w, "Connection: close\r\n\r\n")
	}
	if req.method != "HEAD" {
		w.Write(res.body)
	}
	return w.Flush()
}

func (res response) writeHeaders(w io.Writer) {
	fmt.Fprintf(w, "Date: %s\r\n", time.Now().UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT"))
	fmt.Fprintf(w, "Content-Length: %d\r\n", len(res.body))
	fmt.Fprint(w, "Vary: Accept-Encoding\r\n")
	if res.contentType != "" {
		fmt.Fprintf(w, "Content-Type: %s\r\n", res.contentType)
	}
	if res.encoding != "" {
		fmt.Fprintf(w, "Content-Encoding: %s\r\n", res.encoding)
	}
	if res.allow != "" {
		fmt.Fprintf(w, "Allow: %s\r\n", res.allow)
	}
}

func writeError(w *bufio.Writer, err error) {
	var status requestError
	if !errors.As(err, &status) {
		status = badRequest
	}
	fmt.Fprintf(w, "HTTP/1.1 %s\r\nConnection: close\r\nContent-Length: 0\r\n\r\n", status)
	w.Flush()
}
