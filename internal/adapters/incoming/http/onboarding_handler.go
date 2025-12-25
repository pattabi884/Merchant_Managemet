package http

import (
	"encoding/json"
	"net/http"

	"paywize-backend/internal/core/domain"
	"paywize-backend/internal/core/services"
)

type OnboardingHandler struct {
	service *services.OnboardingService
}

func NewOnboardingHandler(service *services.OnboardingService) *OnboardingHandler {
	return &OnboardingHandler{service: service}
}

func (h *OnboardingHandler) SubmitApplication(w http.ResponseWriter, r *http.Request) {
	// 1. Parse JSON
	// We reuse the Domain struct here for simplicity, or define a specific DTO
	var req domain.OnboardingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// 2. Call Service
	merchant, err := h.service.SubmitApplication(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 3. Respond
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message":     "Application submitted successfully",
		"merchant_id": merchant.ID.String(),
	})
}