# raw-http

A small HTTP/1.x server written in Go. It reads requests directly from a TCP
stream and encodes gzip responses from scratch. It needs Go 1.22 or newer and
has no external dependencies.

## Run

The default address is `127.0.0.1:8080`. To change it, run
`go run ./cmd/raw-http -addr 127.0.0.1:9090`. In a second terminal, try these requests.

| Request      | Response                                       |
| ------------ | ---------------------------------------------- |
| `GET /`      | A plain-text greeting                          |
| `HEAD /`     | The same headers as GET, with no body          |
| `POST /echo` | The request body as `application/octet-stream` |

Unknown paths return 404. Unsupported methods on known paths return 405
with an `Allow` header.
