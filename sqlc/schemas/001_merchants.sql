CREATE TABLE merchants (
    id UUID PRIMARY KEY,
    merchant_uid TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL,
    merchant_name TEXT NOT NULL,
    phone_number TEXT NOT NULL,
    
    -- This is where the magic happens. 
    -- We store the whole struct as a JSON blob.
    business_details JSONB,
    bank_account_details JSONB,
    
    merchant_onboarding_status TEXT NOT NULL DEFAULT 'onboarding_not_started',
    gst_status TEXT DEFAULT 'pending',
    is_approved BOOLEAN DEFAULT FALSE,
    
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);