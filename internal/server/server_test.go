package server

import (
	"bufio"
	"compress/gzip"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

const getRoot = "GET / HTTP/1.1\r\nHost: localhost\r\n"

func TestConcurrentConnections(t *testing.T) {
	address := startServer(t)
	slow := dial(t, address)
	slow.send(t, "POST /echo HTTP/1.1\r\nHost: local\r\nContent-Length: 5\r\n\r\nhe")

	fast := dial(t, address)
	fast.send(t, getRoot+"\r\n")
	if body := fast.readBody(t); body != greeting {
		t.Fatalf("unexpected greeting %q", body)
	}
	slow.send(t, "llo")
	if body := slow.readBody(t); body != "hello" {
		t.Fatalf("unexpected echo %q", body)
	}
}

func TestPipelinedRequests(t *testing.T) {
	client := dial(t, startServer(t))
	client.send(t, "POST /echo HTTP/1.1\r\nHost: local\r\nContent-Length: 4\r\n\r\na\x00\r\n"+
		getRoot+"Connection: keep-alive, Close\r\n\r\n")
	if body := client.readBody(t); body != "a\x00\r\n" {
		t.Fatalf("wrong first body %q", body)
	}
	if body := client.readBody(t); body != greeting {
		t.Fatalf("wrong second body %q", body)
	}
	client.checkClosed(t)
}

func TestChunkedEcho(t *testing.T) {
	client := dial(t, startServer(t))
	client.send(t, "POST /echo HTTP/1.1\r\nHost: local\r\nTransfer-Encoding: chunked\r\n\r\n"+
		"2;ext=test\r\nhi\r\n3\r\n!!!\r\n0\r\nX-End: yes\r\n\r\n")
	if body := client.readBody(t); body != "hi!!!" {
		t.Fatalf("unexpected chunked echo %q", body)
	}
	client.send(t, getRoot+"\r\n")
	client.readBody(t)
}

func TestGzipNegotiatedPerRequest(t *testing.T) {
	client := dial(t, startServer(t))
	client.send(t, getRoot+"accept-encoding: br, GZip;q=0.8\r\n\r\n")
	response := client.read(t, "GET")
	if response.Header.Get("Content-Encoding") != "gzip" || response.Header.Get("Vary") != "Accept-Encoding" {
		t.Fatal(response.Header)
	}
	decoded, err := gzip.NewReader(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if body := readAll(t, decoded); body != greeting {
		t.Fatalf("unexpected decoded response %q", body)
	}
	response.Body.Close()

	client.send(t, getRoot+"Accept-Encoding: *\r\nAccept-Encoding: gzip;q=0\r\n\r\n")
	if body := client.readBody(t); body != greeting {
		t.Fatalf("expected uncompressed response, got %q", body)
	}
}

func TestHeadKeepsNextResponseIntact(t *testing.T) {
	client := dial(t, startServer(t))
	client.send(t, "HEAD / HTTP/1.1\r\nHost: local\r\n\r\n"+getRoot+"\r\n")
	response := client.read(t, "HEAD")
	response.Body.Close()
	if response.ContentLength != int64(len(greeting)) {
		t.Fatal(response.ContentLength)
	}
	client.readBody(t)
}

func TestHTTP10Persistence(t *testing.T) {
	client := dial(t, startServer(t))
	client.send(t, "GET / HTTP/1.0\r\nConnection: keep-alive\r\n\r\n")
	client.readBody(t)
	client.send(t, "GET / HTTP/1.0\r\n\r\n")
	client.readBody(t)
	client.checkClosed(t)
}

func TestInvalidRequestsCloseConnection(t *testing.T) {
	address := startServer(t)
	for _, test := range []struct {
		name    string
		request string
		status  int
	}{
		{"missing host", "GET / HTTP/1.1\r\n\r\n", 400},
		{"duplicate host", getRoot + "Host: other\r\n\r\n", 400},
		{"missing version", "GET / \r\n\r\n", 400},
		{"unsupported version", "GET / HTTP/2.0\r\n\r\n", 505},
		{"bad request line", "GET /\r\n\r\n", 400},
		{"bare LF", "GET / HTTP/1.1\n\n", 400},
		{"invalid name", getRoot + "Content-Length : 1\r\n\r\n", 400},
		{"negative length", getRoot + "Content-Length: -1\r\n\r\n", 400},
		{"duplicate length", getRoot + "Content-Length: 1\r\nContent-Length: 2\r\n\r\n", 400},
		{"ambiguous framing", getRoot + "Content-Length: 3\r\nTransfer-Encoding: chunked\r\n\r\n", 400},
		{"unsupported expectation", getRoot + "Expect: unknown\r\n\r\n", 417},
		{"invalid chunk terminator", getRoot + "Transfer-Encoding: chunked\r\n\r\n1\r\nAB\r\n", 400},
		{"oversized chunk", getRoot + "Transfer-Encoding: chunked\r\n\r\n100001\r\n", 413},
		{"invalid chunk", getRoot + "Transfer-Encoding: chunked\r\n\r\nxyz\r\n", 400},
		{"large body", getRoot + "Content-Length: 1048577\r\n\r\n", 413},
		{"large headers", getRoot + strings.Repeat("X: "+strings.Repeat("a", 5000)+"\r\n", 7) + "\r\n", 431},
	} {
		t.Run(test.name, func(t *testing.T) {
			client := dial(t, address)
			client.send(t, test.request)
			response := client.read(t, "GET")
			if response.StatusCode != test.status {
				t.Fatalf("got %s, want %d", response.Status, test.status)
			}
			readAll(t, response.Body)
			client.checkClosed(t)
		})
	}
}

func startServer(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- Serve(listener) }()
	t.Cleanup(func() {
		listener.Close()
		if err := <-done; !errors.Is(err, net.ErrClosed) {
			t.Errorf("serve: %v", err)
		}
	})
	return listener.Addr().String()
}

type client struct {
	conn   net.Conn
	reader *bufio.Reader
}

func dial(t *testing.T, address string) client {
	t.Helper()
	conn, err := net.DialTimeout("tcp", address, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return client{conn, bufio.NewReader(conn)}
}

func (c client) send(t *testing.T, request string) {
	t.Helper()
	if _, err := io.WriteString(c.conn, request); err != nil {
		t.Fatal(err)
	}
}

func (c client) read(t *testing.T, method string) *http.Response {
	t.Helper()
	response, err := http.ReadResponse(c.reader, &http.Request{Method: method})
	if err != nil {
		t.Fatal(err)
	}
	return response
}

func (c client) readBody(t *testing.T) string {
	t.Helper()
	response := c.read(t, "GET")
	if response.StatusCode != 200 {
		t.Fatal(response.Status)
	}
	return readAll(t, response.Body)
}

func readAll(t *testing.T, body io.ReadCloser) string {
	t.Helper()
	defer body.Close()
	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func (c client) checkClosed(t *testing.T) {
	t.Helper()
	if _, err := c.reader.ReadByte(); err != io.EOF {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestResponseStatus(t *testing.T) {
	address := startServer(t)
	for _, test := range []struct {
		request string
		status  int
		allow   string
	}{
		{"GET /missing HTTP/1.1\r\nHost: local\r\n\r\n", 404, ""},
		{"PUT / HTTP/1.1\r\nHost: local\r\n\r\n", 405, "GET, HEAD"},
		{"GET /echo HTTP/1.1\r\nHost: local\r\n\r\n", 405, "POST"},
		{getRoot + "Accept-Encoding: *;q=0\r\n\r\n", 406, ""},
	} {
		client := dial(t, address)
		client.send(t, test.request)
		response := client.read(t, "GET")
		readAll(t, response.Body)
		if response.StatusCode != test.status || response.Header.Get("Allow") != test.allow {
			t.Errorf("%q got %s, Allow %q", test.request, response.Status, response.Header.Get("Allow"))
		}
	}
}
