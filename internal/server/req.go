package server

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

type Request struct {
	Method  string
	Path    string
	Version string
	Headers map[string]string
	Body    string
}

func parseRequest(conn net.Conn) (*Request, error) {
	reader := bufio.NewReader(conn)

	readLine, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	parts := strings.Fields(readLine)

	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid request line")
	}

	method := parts[0]
	path := parts[1]
	version := parts[2]

	req := &Request{
		Method:  method,
		Path:    path,
		Version: version,
		Headers: make(map[string]string),
	}

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		line = strings.TrimSpace(line)

		if line == "" {
			break
		}

		colonIdx := strings.Index(line, ":")
		if colonIdx > 0 {
			key := strings.TrimSpace(line[:colonIdx])
			value := strings.TrimSpace(line[colonIdx+1:])
			req.Headers[key] = value
		}

	}

	// check for content length and if exist, parse body
	contentLength, ok := req.Headers["content-length"]

	if ok {
		length, _ := strconv.Atoi(contentLength)
		body := make([]byte, length)
		io.ReadFull(reader, body)
		req.Body = string(body)
	}

	return req, nil
}
