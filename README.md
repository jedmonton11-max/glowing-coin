# 🎰 Glowing Coin - Casino Platform

A high-performance online casino backend built with Go, PostgreSQL, and Redis.

## Features

✅ **User Management**
- Secure authentication with JWT
- Account management and balance tracking
- Deposit and withdrawal system

✅ **Games**
- Slots (50% win rate, 2x multiplier)
- Blackjack
- Roulette

✅ **Performance Optimizations**
- Database connection pooling (25 max open, 5 idle connections)
- Transaction safety with row locking for concurrent bets
- Indexed queries for fast lookups
- Real-time WebSocket support
- Redis caching for leaderboards

✅ **Admin Dashboard**
- User management
- Platform statistics
- Settings management

## Quick Start

### Prerequisites
- Docker & Docker Compose
- Go 1.21+ (for local development)
- PostgreSQL 15+

### Run with Docker

```bash
# Clone repository
git clone https://github.com/jedmonton11-max/glowing-coin.git
cd glowing-coin

# Copy environment file
cp .env.example .env

# Start services
docker-compose up
```

API available at: `http://localhost:8080`

### Run Locally

```bash
# Install dependencies
go mod download

# Set environment variables
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=password
export DB_NAME=casino
export PORT=8080

# Run server
go run .
```

## API Endpoints

### Authentication
```bash
# Register
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "player1",
    "email": "player@example.com",
    "password": "secure_password"
  }'

# Login
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "player@example.com",
    "password": "secure_password"
  }'
```

### Account
```bash
# Get account
curl -X GET http://localhost:8080/api/account \
  -H "Authorization: Bearer YOUR_TOKEN"

# Get balance
curl -X GET http://localhost:8080/api/account/balance \
  -H "Authorization: Bearer YOUR_TOKEN"

# Deposit
curl -X POST http://localhost:8080/api/account/deposit \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount": 100.00}'

# Withdraw
curl -X POST http://localhost:8080/api/account/withdraw \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount": 50.00}'
```

### Games
```bash
# Play Slots
curl -X POST http://localhost:8080/api/games/slots/spin \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount": 10.00}'

# Play Blackjack
curl -X POST http://localhost:8080/api/games/blackjack/bet \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount": 25.00}'

# Play Roulette
curl -X POST http://localhost:8080/api/games/roulette/spin \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"amount": 15.00}'
```

### Leaderboard
```bash
curl -X GET http://localhost:8080/api/leaderboard \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## Performance Features

### Database Optimization
- **Connection Pooling**: 25 max connections, 5 idle
- **Indexes**: On `email`, `user_id`, `created_at` columns
- **Row Locking**: Prevents race conditions during concurrent bets
- **Transactions**: Atomic operations for all financial transactions

### Key Queries
```sql
-- Fast user lookup
INDEX idx_users_email ON users(email)

-- Fast transaction queries
INDEX idx_transactions_user_id ON transactions(user_id)
INDEX idx_transactions_created_at ON transactions(created_at)

-- Fast game result queries
INDEX idx_game_results_user_id ON game_results(user_id)
INDEX idx_game_results_created_at ON game_results(created_at)
```

### Race Condition Prevention
```go
// FOR UPDATE locks the row during transaction
SELECT balance FROM users WHERE id = $1 FOR UPDATE
```

## Architecture

```
┌──────────────┐
│   Client     │
└──────┬───────┘
       │ HTTP/WebSocket
       ▼
┌──────────────────────────┐
│   Go API Server          │
│   (Chi Router)           │
└──────────┬───────────────┘
           │
    ┌──────┴──────┐
    ▼             ▼
┌─────────┐  ┌────────┐
│ PostgreSQL│  │ Redis  │
│ (Accounts │  │(Cache) │
│ Bets)     │  └────────┘
└─────────┘
```

## Security

- ✅ Passwords hashed with bcrypt
- ✅ JWT authentication tokens
- ✅ Transaction locks prevent double-spending
- ✅ Row-level locking for concurrent operations
- ✅ SQL prepared statements (no SQL injection)

## Monitoring

- PostgreSQL connection pooling stats
- Redis key-value store for caching
- JSON logging for all API requests
- Error tracking and reporting

## License

Boost Software License 1.0
