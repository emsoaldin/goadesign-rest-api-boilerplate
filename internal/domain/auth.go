package domain

// RegisterUser is the command to create a new account.
type RegisterUser struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
}

// LoginCredentials is the command to authenticate an existing account.
type LoginCredentials struct {
	Email    string
	Password string
}

// AuthTokens is the access token issued after successful authentication.
type AuthTokens struct {
	AccessToken string
	TokenType   string
	ExpiresIn   int64
}
