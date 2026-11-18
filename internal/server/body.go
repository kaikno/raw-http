package server

import (
	"io"
	"strconv"
	"strings"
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
	case len(lengths) > 1 || len(lengths) > 0 && len(encodings) > 0:
		return nil, badRequest
	case len(lengths) == 1:
		return r.readFixedBody(lengths[0])
	case len(encodings) == 0:
		return nil, nil
	case req.version == "HTTP/1.1" && len(encodings) == 1 && strings.EqualFold(encodings[0], "chunked"):
		return r.readChunks()
	default:
		return nil, badRequest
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

func (r *requestReader) readChunks() ([]byte, error) {
	var body []byte
	for {
		size, err := r.readChunkSize()
		if err != nil {
			return nil, err
		}
		if size == 0 {
			return body, r.readTrailers()
		}
		body, err = r.appendChunk(body, size)
		if err != nil {
			return nil, err
		}
	}
}

func (r *requestReader) readChunkSize() (int, error) {
	line, err := r.readLine()
	if err != nil {
		return 0, err
	}
	length, _, _ := strings.Cut(line, ";")
	return parseSize(length, 16)
}

func (r *requestReader) appendChunk(body []byte, size int) ([]byte, error) {
	start := len(body)
	if size > maxBodyBytes-start {
		return nil, bodyTooLarge
	}
	body = append(body, make([]byte, size)...)
	if _, err := io.ReadFull(r.stream, body[start:]); err != nil {
		return nil, err
	}
	if line, err := r.readLine(); err != nil || line != "" {
		return nil, badRequest
	}
	return body, nil
}

func (r *requestReader) readTrailers() error {
	trailers, err := r.readHeaders()
	if err != nil {
		return err
	}
	if trailers["content-length"] != nil || trailers["transfer-encoding"] != nil {
		return badRequest
	}
	return nil
}
