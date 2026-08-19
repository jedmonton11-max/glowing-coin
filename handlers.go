package main

import (
	"database/sql"
	"encoding/json"
	"math/rand"
	"net/http"
	"time"
)

type AccountResponse struct {
	ID      string  `json:"id"`
	Email   string  `json:"email"`
	Balance float64 `json:"balance"`
}

type BalanceResponse struct {
	Balance float64 `json:"balance"`
}

type DepositRequest struct {
	Amount float64 `json:"amount"`
}

type GameResultResponse struct {
	BetAmount      float64 `json:"bet_amount"`
	WinAmount      float64 `json:"win_amount"`
	NewBalance     float64 `json:"new_balance"`
	Result         string  `json:"result"`
}

// Account Handlers

func getAccountHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(string)

	var account AccountResponse
	err := db.QueryRow(
		"SELECT id, email, balance FROM users WHERE id = $1",
		userID,
	).Scan(&account.ID, &account.Email, &account.Balance)

	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(account)
}

func getBalanceHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(string)

	var balance float64
	err := db.QueryRow(
		"SELECT balance FROM users WHERE id = $1",
		userID,
	).Scan(&balance)

	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(BalanceResponse{Balance: balance})
}

func depositHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(string)

	var req DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.Amount <= 0 {
		http.Error(w, "Invalid amount", http.StatusBadRequest)
		return
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Update balance
	_, err = tx.Exec(
		"UPDATE users SET balance = balance + $1 WHERE id = $2",
		req.Amount, userID,
	)
	if err != nil {
		http.Error(w, "Failed to update balance", http.StatusInternalServerError)
		return
	}

	// Record transaction
	_, err = tx.Exec(
		"INSERT INTO transactions (user_id, amount, type, created_at) VALUES ($1, $2, $3, $4)",
		userID, req.Amount, "deposit", time.Now(),
	)
	if err != nil {
		http.Error(w, "Failed to record transaction", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
		return
	}

	var balance float64
	db.QueryRow("SELECT balance FROM users WHERE id = $1", userID).Scan(&balance)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(BalanceResponse{Balance: balance})
}

func withdrawHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(string)

	var req DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.Amount <= 0 {
		http.Error(w, "Invalid amount", http.StatusBadRequest)
		return
	}

	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Check balance with row lock
	var balance float64
	err = tx.QueryRow(
		"SELECT balance FROM users WHERE id = $1 FOR UPDATE",
		userID,
	).Scan(&balance)

	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	if balance < req.Amount {
		http.Error(w, "Insufficient funds", http.StatusBadRequest)
		return
	}

	// Deduct balance
	_, err = tx.Exec(
		"UPDATE users SET balance = balance - $1 WHERE id = $2",
		req.Amount, userID,
	)
	if err != nil {
		http.Error(w, "Failed to update balance", http.StatusInternalServerError)
		return
	}

	// Record transaction
	_, err = tx.Exec(
		"INSERT INTO transactions (user_id, amount, type, created_at) VALUES ($1, $2, $3, $4)",
		userID, req.Amount, "withdrawal", time.Now(),
	)
	if err != nil {
		http.Error(w, "Failed to record transaction", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(); err != nil {
		http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
		return
	}

	var newBalance float64
	db.QueryRow("SELECT balance FROM users WHERE id = $1", userID).Scan(&newBalance)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(BalanceResponse{Balance: newBalance})
}

// Game Handlers

func placeSlotsSpinHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(string)

	var req DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Process slot spin with transaction safety
	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// Check and lock balance
	var balance float64
	err = tx.QueryRow(
		"SELECT balance FROM users WHERE id = $1 FOR UPDATE",
		userID,
	).Scan(&balance)

	if balance < req.Amount {
		http.Error(w, "Insufficient funds", http.StatusBadRequest)
		return
	}

	// Deduct bet
	_, err = tx.Exec(
		"UPDATE users SET balance = balance - $1 WHERE id = $2",
		req.Amount, userID,
	)

	// Calculate result (50% win chance, 2x multiplier)
	isWin := rand.Float64() < 0.5
	winAmount := 0.0
	if isWin {
		winAmount = req.Amount * 2
		_, err = tx.Exec(
			"UPDATE users SET balance = balance + $1 WHERE id = $2",
			winAmount, userID,
		)
	}

	// Record game result
	_, err = tx.Exec(
		"INSERT INTO game_results (user_id, game_type, bet_amount, win_amount, created_at) VALUES ($1, $2, $3, $4, $5)",
		userID, "slots", req.Amount, winAmount, time.Now(),
	)

	if err := tx.Commit(); err != nil {
		http.Error(w, "Failed to commit transaction", http.StatusInternalServerError)
		return
	}

	var newBalance float64
	db.QueryRow("SELECT balance FROM users WHERE id = $1", userID).Scan(&newBalance)

	resultStr := "lose"
	if isWin {
		resultStr = "win"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(GameResultResponse{
		BetAmount:  req.Amount,
		WinAmount:  winAmount,
		NewBalance: newBalance,
		Result:     resultStr,
	})
}

func placeBlackjackBetHandler(w http.ResponseWriter, r *http.Request) {
	// Similar to slots but with Blackjack logic
	userID := r.Context().Value("user_id").(string)
	_ = userID

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "game started"})
}

func placeRouletteBetHandler(w http.ResponseWriter, r *http.Request) {
	// Similar to slots but with Roulette logic
	userID := r.Context().Value("user_id").(string)
	_ = userID

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "game started"})
}

// Leaderboard

func getLeaderboardHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
		SELECT username, balance 
		FROM users 
		ORDER BY balance DESC 
		LIMIT 100
	`)

	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var leaderboard []map[string]interface{}
	for rows.Next() {
		var username string
		var balance float64
		if err := rows.Scan(&username, &balance); err != nil {
			continue
		}
		leaderboard = append(leaderboard, map[string]interface{}{
			"username": username,
			"balance":  balance,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(leaderboard)
}

// Admin Handlers

func getAdminStatsHandler(w http.ResponseWriter, r *http.Request) {
	var totalUsers int
	var totalRevenue float64

	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
	db.QueryRow("SELECT COALESCE(SUM(bet_amount), 0) FROM game_results").Scan(&totalRevenue)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total_users":   totalUsers,
		"total_revenue": totalRevenue,
	})
}

func getAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id, username, email, balance, created_at FROM users LIMIT 1000")
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Balance, &user.Created); err != nil {
			continue
		}
		users = append(users, user)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func updateSettingsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "settings updated"})
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// WebSocket handler for real-time game updates
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("WebSocket endpoint"))
}
