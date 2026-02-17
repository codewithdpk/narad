package main

import (
	"github.com/codewithdpk/narad/internal/server"
)

func main() {
	// Create a new router
	r := server.New()

	// Simple GET endpoint
	r.Handle("GET", "/", func(ctx *server.Context) {
		ctx.JSON(200, []byte(`{"message": "Welcome to narad!"}`))
	})

	// GET endpoint with JSON response
	r.Handle("GET", "/api/users", func(ctx *server.Context) {
		ctx.JSON(200, []byte(`{
			"users": [
				{"id": 1, "name": "Alice"},
				{"id": 2, "name": "Bob"}
			]
		}`))
	})

	// GET endpoint with path parameter
	r.Handle("GET", "/api/users/:id", func(ctx *server.Context) {
		userID := ctx.Params["id"]
		response := `{"id": "` + userID + `", "name": "User ` + userID + `"}`
		ctx.JSON(200, []byte(response))
	})

	// POST endpoint
	r.Handle("POST", "/api/users", func(ctx *server.Context) {
		ctx.JSON(201, []byte(`{"message": "User created", "id": 3}`))
	})

	// Nested routes
	r.Handle("GET", "/api/products/:id/reviews", func(ctx *server.Context) {
		productID := ctx.Params["id"]
		response := `{"productId": "` + productID + `", "reviews": []}`
		ctx.JSON(200, []byte(response))
	})

	// Start the server
	r.Serve(":8080")
}
