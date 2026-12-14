package clients

import "context"

// AuthClient is a stub implementation of the auth microservice client.
type AuthClient struct{}

func NewAuthClient() *AuthClient {
	return &AuthClient{}
}

func (c *AuthClient) UserExists(ctx context.Context, userID int64) (bool, error) {
	return true, nil
}
