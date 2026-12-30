package internal

import (
	"fmt"
	"net"

	"github.com/marwan-alanani/httpServer/internal/http"
)

type HttpRequest struct {
	Header *http.HTTPHeader
}

type Result[T any] struct {
	Value T
	Err   error
}

func HandleHttpConn(conn net.Conn) (*HttpRequest, error) {
	header, _, err := http.ParseHeader(conn)

	if err != nil {
		return nil, err
	}
	fmt.Printf("%+v\n", *header.RequestLine)

	return &HttpRequest{Header: header}, nil
}
