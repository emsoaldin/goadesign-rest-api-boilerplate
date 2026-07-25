package design

import (
	. "goa.design/goa/v3/dsl"
)

// User is the public user representation returned by the API.
var User = Type("User", func() {
	Description("Registered user profile")
	Attribute("id", String, "Unique user identifier", func() {
		Format(FormatUUID)
		Example("550e8400-e29b-41d4-a716-446655440000")
	})
	Attribute("firstName", String, "User first name", func() {
		MinLength(1)
		MaxLength(100)
		Example("Jane")
	})
	Attribute("lastName", String, "User last name", func() {
		MinLength(1)
		MaxLength(100)
		Example("Doe")
	})
	Attribute("email", String, "User email address", func() {
		Format(FormatEmail)
		Example("jane.doe@example.com")
	})
	Attribute("createdAt", String, "Account creation timestamp (RFC3339)", func() {
		Format(FormatDateTime)
		Example("2026-01-15T10:30:00Z")
	})
	Attribute("updatedAt", String, "Last update timestamp (RFC3339)", func() {
		Format(FormatDateTime)
		Example("2026-01-15T10:30:00Z")
	})
	Required("id", "firstName", "lastName", "email", "createdAt", "updatedAt")
})

// RegisterPayload is the body accepted by POST /register.
var RegisterPayload = Type("RegisterPayload", func() {
	Description("Credentials and profile data required to create a new account")
	Attribute("firstName", String, "User first name", func() {
		MinLength(1)
		MaxLength(100)
		Example("Jane")
	})
	Attribute("lastName", String, "User last name", func() {
		MinLength(1)
		MaxLength(100)
		Example("Doe")
	})
	Attribute("email", String, "User email address", func() {
		Format(FormatEmail)
		Example("jane.doe@example.com")
	})
	Attribute("password", String, "Account password", func() {
		MinLength(8)
		MaxLength(72)
		Example("Str0ngP@ssw0rd")
	})
	Required("firstName", "lastName", "email", "password")
})

// LoginPayload is the body accepted by POST /login.
var LoginPayload = Type("LoginPayload", func() {
	Description("Email and password used to authenticate and obtain a JWT")
	Attribute("email", String, "User email address", func() {
		Format(FormatEmail)
		Example("jane.doe@example.com")
	})
	Attribute("password", String, "Account password", func() {
		MinLength(8)
		MaxLength(72)
		Example("Str0ngP@ssw0rd")
	})
	Required("email", "password")
})

// AuthResult is returned after a successful login (and optionally register).
var AuthResult = Type("AuthResult", func() {
	Description("Access token issued after successful authentication")
	Attribute("accessToken", String, "JWT access token", func() {
		Example("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI1NTBlODQwMC1lMjliLTQxZDQtYTcxNi00NDY2NTU0NDAwMDAiLCJlbWFpbCI6ImphbmUuZG9lQGV4YW1wbGUuY29tIiwic2NvcGVzIjpbImFwaTpyZWFkIiwiYXBpOndyaXRlIl0sImV4cCI6MTczNzAwMDAwMH0.signature")
	})
	Attribute("tokenType", String, "Token type (always Bearer)", func() {
		Example("Bearer")
	})
	Attribute("expiresIn", Int64, "Token lifetime in seconds", func() {
		Example(3600)
	})
	Attribute("user", User, "Authenticated user profile")
	Required("accessToken", "tokenType", "expiresIn", "user")
})
