package graph

import (
	"context"
	"time"
)

// MockAuthenticator implements Authenticator interface for mock authentication
type MockAuthenticator struct {
	auth *Auth
}

// NewMockAuthenticator creates a new MockAuthenticator
func NewMockAuthenticator() *MockAuthenticator {
	// Authentication fixtures must not replace the process HTTP transport.
	return &MockAuthenticator{auth: &Auth{AccessToken: "mock-access-token", RefreshToken: "mock-refresh-token", ExpiresAt: time.Now().Add(time.Hour).Unix(), Account: "mock@example.com"}}
}

// Authenticate performs mock authentication and returns Auth information
func (ma *MockAuthenticator) Authenticate() (*Auth, error) {
	return ma.AuthenticateWithContext(context.Background())
}

// AuthenticateWithContext performs mock authentication with context and returns Auth information
func (ma *MockAuthenticator) AuthenticateWithContext(_ctx context.Context) (*Auth, error) {
	return ma.auth, nil
}

// Refresh refreshes the mock authentication tokens (no-op for mock)
func (ma *MockAuthenticator) Refresh() error {
	return ma.RefreshWithContext(context.Background())
}

// RefreshWithContext refreshes the mock authentication tokens with context (no-op for mock)
func (ma *MockAuthenticator) RefreshWithContext(_ctx context.Context) error {
	return nil
}

// GetAuth returns the current Auth information
func (ma *MockAuthenticator) GetAuth() *Auth {
	return ma.auth
}
