package domain

import (
	"time"

	"github.com/google/uuid"
)

// --- Enums (Constants) ---
const (
	StatusPending   = "pending"
	StatusSubmitted = "submitted"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
)

// You were missing this block! The Admin Service needs these.
const (
	OnboardingActive   = "active"
	OnboardingInactive = "inactive"
	OnboardingPending  = "approval_pending"
)

// --- Core Entity ---
type Merchant struct {
	ID           uuid.UUID
	MerchantUID  string
	Email        string
	MerchantName string
	PhoneNumber  string

	// FIX: Spelling corrected from "Buisness" to "Business"
	BusinessDetails    *BusinessDetails
	BankAccountDetails *BankAccountDetails

	Progress                 int
	MerchantOnboardingStatus string
	IsApproved               bool

	CreatedAt time.Time
	UpdatedAt time.Time
}

// --- Value Objects ---

type BusinessDetails struct {
	BusinessType string `json:"business_type"`
	GSTNumber    string `json:"gst_number"`
	PANNumber    string `json:"pan_number"`
}

type BankAccountDetails struct {
	AccountNumber string `json:"account_number"`
	IFSC          string `json:"ifsc"`
	BankName      string `json:"bank_name"`
}

// ... inside domain package

// OnboardingRequest represents the raw data coming from the frontend
type OnboardingRequest struct {
	Email           string          `json:"email"`
	MerchantName    string          `json:"merchant_name"`
	PhoneNumber     string          `json:"phone_number"`
	BusinessDetails BusinessDetails `json:"business_details"`
}
