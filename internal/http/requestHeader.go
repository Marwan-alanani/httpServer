package http

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
)

var HttpMethods = []string{"GET", "PUT", "POST", "DELETE", "PATCH"}

type HTTPHeader struct {
	RequestLine *RequestLine
	headers     map[string]string
}

type RequestLine struct {
	Version string
	Path    string
	Method  string
}

const maxHeaderSize = 4096 * 4
const SEP = "\r\n\r\n"

var ErrInvalidHTTPVersion = errors.New("Can only parse HTTP 1.1")
var ErrInvalidHTTPMethod = errors.New("Method %s is not among the valid methods: %v")
var ErrHeaderSizeExceedsMax = fmt.Errorf("Header size exceeds %d", maxHeaderSize)
var ErrInvalidRequestLine = errors.New("Invalid request line")

func ParseHeader(stream io.Reader) (*HTTPHeader, []byte, error) {
	chunk := make([]byte, 4096)
	var buffer []byte
	totalConsumed := 0
	var left, right []byte
	var endIdx int
	for {
		n, err := stream.Read(chunk)
		totalConsumed += n

		if n == 0 {
			break
		}

		if totalConsumed > maxHeaderSize {
			return nil, nil, ErrHeaderSizeExceedsMax
		}

		if err != nil {
			return nil, nil, err
		}

		buffer = append(buffer, chunk[:n]...)
		idx := bytes.Index(buffer[totalConsumed-n:], []byte("\r\n\r\n"))
		if idx != -1 {
			endIdx = totalConsumed - n + idx
			break
		}
	}
	left, right = buffer[:endIdx], buffer[endIdx+len(SEP):]
	requestLine, _, err := parseRequestLine(left)
	if err != nil {
		return nil, right, err
	}
	return &HTTPHeader{RequestLine: requestLine, headers: nil}, right, nil

}

func parseRequestLine(lines []byte) (*RequestLine, [][]byte, error) {
	parts := bytes.Split(lines, []byte("\r\n"))
	firstLine := parts[0]
	rem := parts[1:]
	firstLineParts := bytes.Split(firstLine, []byte(" "))

	if len(firstLineParts) != 3 {
		return nil,
			rem,
			ErrInvalidRequestLine
	}

	if !(slices.Contains(HttpMethods, string(firstLineParts[0]))) {
		return nil,
			rem,
			fmt.Errorf("Method %s is not among the valid methods: %v", string(parts[0]), HttpMethods)
	}

	if !(bytes.Equal([]byte("HTTP/1.1"), firstLineParts[2])) {
		return nil,
			rem,
			ErrInvalidHTTPVersion
	}
	return &RequestLine{
			Version: string(firstLineParts[2]),
			Path:    string(firstLineParts[1]),
			Method:  string(firstLineParts[0]),
		},
		rem,
		nil

}
