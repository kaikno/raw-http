package server

import (
	"bufio"
	"strings"
)

const (
	maxLineBytes   = 8 << 10
	maxHeaderBytes = 32 << 10
)

type requestError string

func (e requestError) Error() string { return string(e) }

const (
	badRequest         requestError = "400 Bad Request"
	headersTooLarge    requestError = "431 Request Header Fields Too Large"
	unsupportedVersion requestError = "505 HTTP Version Not Supported"
)

type request struct {
	method  string
	path    string
	version string
	headers headers
	body    []byte
}

// One metadata budget covers the request line, fields, chunk headers and trailers.
type requestReader struct {
	stream    *bufio.Reader
	remaining int
}

func readRequest(stream *bufio.Reader) (request, error) {
	r := requestReader{stream: stream, remaining: maxHeaderBytes}
	req, err := r.readHead()
	if err != nil {
		return request{}, err
	}
	req.body, err = r.readBody(req)
	return req, err
}

func (r *requestReader) readHead() (request, error) {
	line, err := r.readLine()
	if err != nil {
		return request{}, err
	}
	req, err := parseRequestLine(line)
	if err != nil {
		return request{}, err
	}
	req.headers, err = r.readHeaders()
	if err != nil {
		return request{}, err
	}
	if !req.validHost() {
		return request{}, badRequest
	}
	return req, nil
}

func parseRequestLine(line string) (request, error) {
	method, rest, _ := strings.Cut(line, " ")
	target, version, ok := strings.Cut(rest, " ")
	if !ok || !validToken(method) || !validTarget(target) || !validVersion(version) {
		return request{}, badRequest
	}
	if version != "HTTP/1.1" && version != "HTTP/1.0" {
		return request{}, unsupportedVersion
	}
	path, _, _ := strings.Cut(target, "?")
	return request{method: method, path: path, version: version}, nil
}

func validVersion(version string) bool {
	return len(version) == 8 && strings.HasPrefix(version, "HTTP/") &&
		version[5] >= '0' && version[5] <= '9' && version[6] == '.' &&
		version[7] >= '0' && version[7] <= '9'
}

func validTarget(target string) bool {
	if !strings.HasPrefix(target, "/") {
		return false
	}
	for i := range len(target) {
		if target[i] <= ' ' || target[i] >= 127 || target[i] == '#' {
			return false
		}
	}
	return true
}

func (r *requestReader) readLine() (string, error) {
	line, err := r.stream.ReadSlice('\n')
	r.remaining -= len(line)
	if err == bufio.ErrBufferFull || r.remaining < 0 {
		return "", headersTooLarge
	}
	if err != nil {
		return "", err
	}
	if len(line) < 2 || line[len(line)-2] != '\r' {
		return "", badRequest
	}
	value := string(line[:len(line)-2])
	if !validValue(value) {
		return "", badRequest
	}
	return value, nil
}

func validValue(value string) bool {
	for i := range len(value) {
		b := value[i]
		if b == 127 || b < ' ' && b != '\t' {
			return false
		}
	}
	return true
}
