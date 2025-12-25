package services

import (
	"fmt"
	"context"
	"errors"
	"paywize-backend/internal/core/domain"
	"paywize-backend/internal/core/ports"

	"github.com/google/uuid"
)

type AdminService struct{
	repo ports.MerchantRepository
	keycloak ports.AuthProvider
}

func NewAdminService(repo ports.MerchantRepository, kc ports.AuthProvider) *AdminService{

return &AdminService{
	repo:   repo,
	keycloak: kc,
}

}

type AdminUpdateInput struct {
	MerchantOnboardingStatus *string // Pointer allows us to check for nil (missing)
	GSTStatus                *string
	AccountDetailsStatus     *string
}

func (s *AdminService) UpdateMerchantStatus(ctx context.Context, id uuid.UUID, input AdminUpdateInput) error{

	merchant, err := s.repo.GetByID(ctx, id)
	if err != nil {
		fmt.Printf("DEBUG ERROR: Repo returned: %v\n", err)
		return errors.New("merchant not found")
	}
	if merchant == nil {
		return errors.New("merchant does not exist ")
		}

		//apply changes only update fields that admin actully sent not nil)

	if input.MerchantOnboardingStatus != nil {
		merchant.MerchantOnboardingStatus = *input.MerchantOnboardingStatus

		if *input.MerchantOnboardingStatus == domain.OnboardingActive{
			merchant.IsApproved = true
			// trigger key cloak ROle Grant
			 err := s.keycloak.GrantMerchantRole(ctx, merchant.MerchantUID)
			 if err != nil{
				return errors.New("failed to update key cloak permissions")
			 }
		}
	}

	if input.GSTStatus != nil {
		if merchant.BusinessDetails == nil{
			merchant.BusinessDetails = &domain.BusinessDetails{}
		}
			//real app we would map our pending / approved her but for now e will assume its a status field 
			// In the real code, you would have: merchant.BusinessDetails.VerificationStatus = *input.GSTStatus
		}
		err = s.repo.Update(ctx, merchant)
		if err != nil {
			return errors.New("failed to save updates")
		}
		return nil
	}

