package main

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func setupRouter() *chi.Mux {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Public routes
	r.Post("/api/auth/register", registerHandler)
	r.Post("/api/auth/login", loginHandler)

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)

		// Account
		r.Get("/api/account", getAccountHandler)
		r.Get("/api/account/balance", getBalanceHandler)
		r.Post("/api/account/deposit", depositHandler)
		r.Post("/api/account/withdraw", withdrawHandler)

		// Games
		r.Post("/api/games/slots/spin", placeSlotsSpinHandler)
		r.Post("/api/games/blackjack/bet", placeBlackjackBetHandler)
		r.Post("/api/games/roulette/spin", placeRouletteBetHandler)

		// Leaderboard
		r.Get("/api/leaderboard", getLeaderboardHandler)

		// WebSocket
		r.HandleFunc("/ws/games/{gameId}", handleWebSocket)
	})

	// Admin routes
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)
		r.Use(adminMiddleware)

		r.Get("/api/admin/stats", getAdminStatsHandler)
		r.Get("/api/admin/users", getAllUsersHandler)
		r.Post("/api/admin/settings", updateSettingsHandler)
	})

	return r
}
