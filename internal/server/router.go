package server

import (
	"fmt"
	"net"
	"strings"
)

type Handler func(ctx *Context)

type Node struct {
	path      string
	handler   Handler
	childrens []*Node
	param     string // parameter name if this is a :param segment
	wildcard  bool
}

type Router struct {
	trees map[string]*Node
}

func New() *Router {
	return &Router{
		trees: make(map[string]*Node),
	}
}

func (r *Router) Handle(method string, path string, handler Handler) {
	if r.trees[method] == nil {
		r.trees[method] = &Node{}
	}
	r.insert(r.trees[method], path, handler)
}

func (r *Router) insert(root *Node, path string, handler Handler) {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	current := root
	for _, seg := range segments {
		if seg == "" {
			continue
		}

		var child *Node
		isParam := strings.HasPrefix(seg, ":")

		for _, c := range current.childrens {
			if isParam && c.param != "" {
				child = c
				break
			} else if !isParam && c.path == seg {
				child = c
				break
			}
		}

		if child == nil {
			child = &Node{}
			if isParam {
				child.param = seg[1:]
			} else {
				child.path = seg
			}

			current.childrens = append(current.childrens, child)
		}

		current = child
	}

	current.handler = handler
}

func (r *Router) lookup(method string, path string) (Handler, map[string]string) {
	root := r.trees[method]

	if root == nil {
		return nil, nil
	}

	params := make(map[string]string)
	segments := strings.Split(strings.Trim(path, "/"), "/")

	current := root

	for _, seg := range segments {
		if seg == "" {
			continue
		}

		var matched *Node

		for _, child := range current.childrens {
			if child.path == seg {
				matched = child
				break
			}
		}

		if matched == nil {
			for _, child := range current.childrens {
				if child.param != "" {
					matched = child
					params[child.param] = seg
				}
			}
		}

		if matched == nil {
			return nil, nil
		}
		current = matched
	}

	return current.handler, params
}

func (r *Router) sendError(conn net.Conn, status int, msg string) {
	body := fmt.Sprintf(`{"error":"%s"}`, msg)
	resp := fmt.Sprintf("HTTP/1.1 %d %s\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n%s",
		status, msg, len(body), body)
	conn.Write([]byte(resp))
}
