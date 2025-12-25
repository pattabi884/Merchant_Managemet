package keycloak

import (
	"context"
	"fmt"
)

type KeycloakClient struct {
	// In real life, you'd put the Keycloak URL and ClientSecret here
}

func NewKeycloakClient() *KeycloakClient {
	return &KeycloakClient{}
}

// GrantMerchantRole currently just prints to console (Simulation)
// This lets us run the app without needing a real Keycloak server running today.
func (k *KeycloakClient) GrantMerchantRole(ctx context.Context, userID string) error {
	fmt.Printf("[Keycloak Adapter] SUCCESS: Granted 'Merchant' role to user %s\n", userID)
	return nil
}