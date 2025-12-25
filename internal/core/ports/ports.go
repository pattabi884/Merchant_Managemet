package ports

import (
	"context"
	"paywize-backend/internal/core/domain"

	"github.com/google/uuid"
)

type MerchantRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Merchant, error)
	Create(ctx context.Context, merchant *domain.Merchant) error
	Update(ctx context.Context, merchant *domain.Merchant) error
}

type AuthProvider interface {
	GrantMerchantRole(ctx context.Context, keycloakUserID string) error
}
