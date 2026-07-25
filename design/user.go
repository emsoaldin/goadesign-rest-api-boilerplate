package design

import (
	. "goa.design/goa/v3/dsl"
)

var _ = Service("user", func() {
	Description("User registration, authentication, and profile endpoints.")

	Error("bad_request", ErrorResult, "Invalid request payload")
	Error("unauthorized", ErrorResult, "Invalid credentials or missing/invalid token")
	Error("conflict", ErrorResult, "Resource already exists")
	Error("not_found", ErrorResult, "Resource not found")

	HTTP(func() {
		Path("/api/v1")
		Response("bad_request", StatusBadRequest)
		Response("unauthorized", StatusUnauthorized)
		Response("conflict", StatusConflict)
		Response("not_found", StatusNotFound)
	})

	Method("register", func() {
		Description("Register a new user account.")
		Meta("openapi:summary", "Register user")

		NoSecurity()

		Payload(RegisterPayload)
		Result(AuthResult)

		HTTP(func() {
			POST("/register")
			Response(StatusCreated)
		})
	})

	Method("login", func() {
		Description("Authenticate with email and password and receive a JWT access token.")
		Meta("openapi:summary", "Login")

		NoSecurity()

		Payload(LoginPayload)
		Result(AuthResult)

		HTTP(func() {
			POST("/login")
			Response(StatusOK)
		})
	})

	Method("me", func() {
		Description("Return the authenticated user's profile. Requires a valid JWT access token.")
		Meta("openapi:summary", "Get current user")

		Security(JWTAuth, func() {
			Scope("api:read")
		})

		Payload(func() {
			Token("token", String, "JWT access token", func() {
				Description("JWT used for authentication (Authorization: Bearer <token>)")
				Example("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAwMDAifQ.signature")
			})
			Required("token")
		})
		Result(User)

		HTTP(func() {
			GET("/me")
			Response(StatusOK)
		})
	})
})
