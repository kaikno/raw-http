package server

import (
	"io"
	"strconv"
)

const maxBodyBytes = 1 << 20

const (
	bodyTooLarge      requestError = "413 Content Too Large"
	expectationFailed requestError = "417 Expectation Failed"
)

func (r *requestReader) readBody(req request) ([]byte, error) {
	lengths := req.headers["content-length"]
	encodings := req.headers["transfer-encoding"]
	switch {
	case req.headers["expect"] != nil:
		return nil, expectationFailed
	case len(lengths) > 1 || len(encodings) > 0:
		return nil, badRequest
	case len(lengths) == 1:
		return r.readFixedBody(lengths[0])
	default:
		return nil, nil
	}
}

func (r *requestReader) readFixedBody(length string) ([]byte, error) {
	size, err := parseSize(length, 10)
	if err != nil {
		return nil, err
	}
	body := make([]byte, size)
	_, err = io.ReadFull(r.stream, body)
	return body, err
}

func parseSize(value string, base int) (int, error) {
	size, err := strconv.ParseUint(value, base, 64)
	if err != nil {
		return 0, badRequest
	}
	if size > maxBodyBytes {
		return 0, bodyTooLarge
	}
	return int(size), nil
}
