package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"paywize-backend/internal/core/services"
)

type AdminHandler struct {
	service *services.AdminService
}

func NewAdminHandler(service *services.AdminService) *AdminHandler {
	return &AdminHandler{service: service}
}

func (h *AdminHandler) UpdateMerchantStatus(w http.ResponseWriter, r *http.Request) {
	// FIX 1: Correct function name is URLParam (capital L)
	idStr := chi.URLParam(r, "merchant_id")

	// FIX 2: You forgot the uuid.Parse function!
	// You must call the function before checking the error.
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid Merchant ID", http.StatusBadRequest)
		return
	}

	type UpdateRequest struct {
		MerchantOnboardingStatus *string `json:"merchant_onboarding_status"`
		GSTStatus                *string `json:"gst_status"`
		AccountDetailsStatus     *string `json:"account_details_status"`
	}

	// FIX 3: Spelling correction (UpadateRequest -> UpdateRequest)
	var req UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	input := services.AdminUpdateInput{
		MerchantOnboardingStatus: req.MerchantOnboardingStatus,
		// FIX 4: Spelling correction (GSTStaus -> GSTStatus)
		GSTStatus:            req.GSTStatus,
		AccountDetailsStatus: req.AccountDetailsStatus,
	}

	err = h.service.UpdateMerchantStatus(r.Context(), id, input)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"message": "status updated successfully"}`))
}