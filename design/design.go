package design

import (
	. "goa.design/goa/v3/dsl"
)

var _ = API("boilerplate", func() {
	Title("Goa Design REST API Boilerplate")
	Description("A reusable REST API boilerplate built with Goa Design, featuring JWT auth and a swappable database adapter.")
	Version("1.0.0")
	Server("boilerplate", func() {
		Host("localhost", func() {
			URI("http://localhost:8080")
		})
	})
})

// JWTAuth secures endpoints that require a valid JWT access token.
var JWTAuth = JWTSecurity("jwt", func() {
	Description("JWT-based authentication. Obtain a token via POST /login.")
	Scope("api:read", "Read access to protected resources")
	Scope("api:write", "Write access to protected resources")
})
