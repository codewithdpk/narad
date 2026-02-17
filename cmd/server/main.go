package main

import "github.com/codewithdpk/narad/internal/server"

func main() {
	r := server.New()

	r.Handle("GET", "/api/users", func(ctx *server.Context) {
		ctx.JSON(200, []byte(`{ status: 'ok'}`))
	})

	r.Serve(":4000")
}
