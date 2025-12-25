package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"paywize-backend/internal/core/domain"
	"paywize-backend/internal/core/ports"
)

type OnboardingService struct {
	repo ports.MerchantRepository
}

func NewOnboardingService(repo ports.MerchantRepository) *OnboardingService {
	return &OnboardingService{repo: repo}
}

func (s *OnboardingService) SubmitApplication(ctx context.Context, req domain.OnboardingRequest) (*domain.Merchant, error) {
	// 1. Validation (Example)
	if req.Email == "" || req.MerchantName == "" {
		return nil, errors.New("email and merchant name are required")
	}

	// 2. Create the Domain Entity
	// In a real app, you would check if email exists here first!
	newMerchant := &domain.Merchant{
		ID:           uuid.New(),
		MerchantUID:  uuid.New().String(), // In real life, this might come from Keycloak
		Email:        req.Email,
		MerchantName: req.MerchantName,
		PhoneNumber:  req.PhoneNumber,
		BusinessDetails: &domain.BusinessDetails{
			BusinessType: req.BusinessDetails.BusinessType,
			GSTNumber:    req.BusinessDetails.GSTNumber,
		},
		MerchantOnboardingStatus: domain.StatusPending, // "pending"
		IsApproved:               false,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}

	// 3. Save to DB
	err := s.repo.Create(ctx, newMerchant)
	if err != nil {
		return nil, errors.New("failed to save application")
	}

	return newMerchant, nil
}