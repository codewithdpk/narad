package server

type Response struct {
	StatusCode int
	StatusText string
	Headers    map[string]string
	Body       string
}
