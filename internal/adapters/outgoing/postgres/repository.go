package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"paywize-backend/internal/adapters/outgoing/postgres/generated"
	"paywize-backend/internal/core/domain"
)

type PostgresRepository struct {
	db      *pgxpool.Pool
	queries *generated.Queries
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		db:      db,
		queries: generated.New(db),
	}
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Merchant, error) {
	// CONVERSION 1: google/uuid -> pgtype.UUID
	pgID := pgtype.UUID{Bytes: id, Valid: true}

	row, err := r.queries.GetMerchantByID(ctx, pgID)
	if err != nil {
		return nil, err
	}

	merchant := &domain.Merchant{
		// CONVERSION 2: pgtype.UUID -> google/uuid
		ID:                       row.ID.Bytes,
		MerchantUID:              row.MerchantUid,
		Email:                    row.Email,
		MerchantName:             row.MerchantName,
		PhoneNumber:              row.PhoneNumber,
		MerchantOnboardingStatus: row.MerchantOnboardingStatus,
		IsApproved:               row.IsApproved.Bool,
		CreatedAt:                row.CreatedAt.Time,
		UpdatedAt:                row.UpdatedAt.Time,
	}

	if len(row.BusinessDetails) > 0 {
		var bd domain.BusinessDetails
		if err := json.Unmarshal(row.BusinessDetails, &bd); err == nil {
			merchant.BusinessDetails = &bd
		}
	}

	if len(row.BankAccountDetails) > 0 {
		var bad domain.BankAccountDetails
		if err := json.Unmarshal(row.BankAccountDetails, &bad); err == nil {
			merchant.BankAccountDetails = &bad
		}
	}

	return merchant, nil
}

func (r *PostgresRepository) Update(ctx context.Context, merchant *domain.Merchant) error {
	var businessDetailsJSON []byte
	if merchant.BusinessDetails != nil {
		businessDetailsJSON, _ = json.Marshal(merchant.BusinessDetails)
	}

	var bankDetailsJSON []byte
	if merchant.BankAccountDetails != nil {
		bankDetailsJSON, _ = json.Marshal(merchant.BankAccountDetails)
	}

	params := generated.UpdateMerchantParams{
		// CONVERSION: google/uuid -> pgtype.UUID
		ID:                       pgtype.UUID{Bytes: merchant.ID, Valid: true},
		MerchantOnboardingStatus: merchant.MerchantOnboardingStatus,
		IsApproved:               pgtype.Bool{Bool: merchant.IsApproved, Valid: true},
		BusinessDetails:          businessDetailsJSON,
		BankAccountDetails:       bankDetailsJSON,
	}

	err := r.queries.UpdateMerchant(ctx, params)
	if err != nil {
		return errors.New("database update failed")
	}
	return nil
}

// Create saves a new merchant to the database
func (r *PostgresRepository) Create(ctx context.Context, merchant *domain.Merchant) error {

	// 1. Pack struct -> JSON
	var businessDetailsJSON []byte
	if merchant.BusinessDetails != nil {
		businessDetailsJSON, _ = json.Marshal(merchant.BusinessDetails)
	}

	// 2. Prepare Params for SQLC
	params := generated.CreateMerchantParams{
		// Convert google/uuid -> pgtype.UUID
		ID:                       pgtype.UUID{Bytes: merchant.ID, Valid: true},
		MerchantUid:              merchant.MerchantUID,
		Email:                    merchant.Email,
		MerchantName:             merchant.MerchantName,
		PhoneNumber:              merchant.PhoneNumber,
		MerchantOnboardingStatus: merchant.MerchantOnboardingStatus,
		BusinessDetails:          businessDetailsJSON,
		CreatedAt:                pgtype.Timestamp{Time: merchant.CreatedAt, Valid: true},
		UpdatedAt:                pgtype.Timestamp{Time: merchant.UpdatedAt, Valid: true},
	}

	// 3. Execute
	err := r.queries.CreateMerchant(ctx, params)
	if err != nil {
		return errors.New("failed to create merchant")
	}
	return nil
}
