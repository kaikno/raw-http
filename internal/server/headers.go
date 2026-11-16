package server

import "strings"

type headers map[string][]string

func (req request) validHost() bool {
	hosts := req.headers["host"]
	if len(hosts) == 0 {
		return req.version == "HTTP/1.0"
	}
	return len(hosts) == 1 && hosts[0] != "" && !strings.ContainsAny(hosts[0], " \t,/@")
}

func (r *requestReader) readHeaders() (headers, error) {
	fields := make(headers)
	for {
		line, err := r.readLine()
		if err != nil {
			return nil, err
		}
		if line == "" {
			return fields, nil
		}
		if err := fields.add(line); err != nil {
			return nil, err
		}
	}
}

func (h headers) add(line string) error {
	name, value, ok := strings.Cut(line, ":")
	if !ok || !validToken(name) {
		return badRequest
	}
	name = strings.ToLower(name)
	h[name] = append(h[name], strings.Trim(value, " \t"))
	return nil
}

func validToken(s string) bool {
	for _, c := range s {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' {
			continue
		}
		if !strings.ContainsRune("!#$%&'*+-.^_`|~", c) {
			return false
		}
	}
	return s != ""
}
