package http

import (
	"net/http"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewRouter sets up the API map
func NewRouter(adminHandler *AdminHandler, onboardingHandler *OnboardingHandler) http.Handler {
	r := chi.NewRouter()

	// Standard Middlewares (Logging, Recovery)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	
	// API Routes
	r.Post("/merchants/onboard", onboardingHandler.SubmitApplication)
	r.Route("/admin", func(r chi.Router) {
		// In the future, add AuthMiddleware here!
		
		r.Patch("/merchants/{merchant_id}/status", adminHandler.UpdateMerchantStatus)
	})

	return r
}