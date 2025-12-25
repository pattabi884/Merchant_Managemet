-- name: CreateMerchant :exec
INSERT INTO merchants (
    id, merchant_uid, email, merchant_name, phone_number, 
    business_details, merchant_onboarding_status, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
);

-- name: GetMerchantByID :one
SELECT * FROM merchants
WHERE id = $1 LIMIT 1;

-- name: UpdateMerchant :exec
UPDATE merchants
SET 
    merchant_onboarding_status = $2,
    is_approved = $3,
    business_details = $4,
    bank_account_details = $5,
    updated_at = NOW()
WHERE id = $1;