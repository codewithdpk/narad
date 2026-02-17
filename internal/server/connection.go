package server

import (
	"fmt"
	"net"
)

type Context struct {
	Conn    net.Conn
	Method  string
	Path    string
	Version string
	Headers map[string]string
	Body    string
	Params  map[string]string
}

func (r *Router) Serve(addr string) {
	// create a tcp listener on port
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		panic(err)
	}

	defer listener.Close()

	fmt.Printf("TCP Server listening on %s", addr)

	for {
		// accept incoming connections
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting the connection: ", err)
			continue
		}

		go r.HandleConnection(conn)
	}
}

func (r *Router) HandleConnection(conn net.Conn) {
	defer conn.Close()

	req, err := parseRequest(conn)
	if err != nil {
		fmt.Println(err)
		return
	}

	handler, params := r.lookup(req.Method, req.Path)

	if handler == nil {
		r.sendError(conn, 404, "Not found")
		return
	}

	ctx := &Context{
		Conn:    conn,
		Method:  req.Method,
		Path:    req.Path,
		Version: req.Version,
		Headers: req.Headers,
		Body:    req.Body,
		Params:  params,
	}

	handler(ctx)

}

func (c *Context) WriteResponse(status int, contentType string, body []byte) {
	statusText := map[int]string{
		200: "OK", 201: "Created", 204: "No Content",
		400: "Bad Request", 404: "Not Found", 500: "Internal Server Error",
	}

	resp := fmt.Sprintf("HTTP/1.1 %d %s\r\n", status, statusText[status])
	resp += fmt.Sprintf("Content-Type: %s\r\n", contentType)
	resp += fmt.Sprintf("Content-Length: %d\r\n", len(body))
	resp += "Connection: close\r\n"
	resp += "\r\n"

	c.Conn.Write([]byte(resp))
	c.Conn.Write(body)
}

func (c *Context) JSON(status int, data []byte) {
	c.WriteResponse(status, "application/json", data)
}
