# System Design

## Architecture Overview

This service follows **Clean Architecture** (Hexagonal Architecture) principles, with clear separation between business logic and infrastructure concerns.

```
┌─────────────────────────────────────────────────────────────┐
│                     Delivery Layer                          │
│              (Gin HTTP Handlers + Middleware)                │
├─────────────────────────────────────────────────────────────┤
│                     Usecase Layer                           │
│               (Business Logic + Orchestration)              │
├─────────────────────────────────────────────────────────────┤
│                     Domain Layer                            │
│            (Entities + Interfaces + Errors)                 │
├─────────────────────────────────────────────────────────────┤
│                       Repo Layer                            │
│              (PostgreSQL + Redis Implementations)           │
└─────────────────────────────────────────────────────────────┘
```

## Dependency Flow

```
Delivery → Usecase → Domain ← Repo
```

- **Domain** layer has zero external dependencies
- **Usecase** depends only on domain interfaces
- **Repo Layer** implements domain interfaces
- **Delivery** calls usecase methods

## Data Flow — Withdraw

```
Client
  │
  ▼
[API Key Middleware] → 401 if invalid
  │
  ▼
[Rate Limiter] → 429 if exceeded
  │
  ▼
[Wallet Handler]
  │ Parse Idempotency-Key header
  │ Parse and validate request body
  │
  ▼
[Wallet Usecase]
  │
  ├─1─ Check Redis for cached idempotency result → return cached if found
  │
  ├─2─ Check DB for existing transaction by idempotency_key → return if found
  │
  ├─3─ BEGIN TRANSACTION
  │    ├── SELECT wallet FOR UPDATE (row lock)
  │    ├── Validate balance >= amount
  │    ├── INSERT transaction record
  │    └── UPDATE wallet balance
  │    COMMIT
  │
  └─4─ (Async) Cache idempotency result + Invalidate balance cache
```

## Data Flow — Balance Inquiry

```
Client → [API Key MW] → [Rate Limiter] → [Handler] → [Usecase]
                                                         │
                                                    ┌────┴────┐
                                                    │  Redis   │
                                                    │  Cache?  │
                                                    └────┬────┘
                                                    HIT  │  MISS
                                                    ┌────┴────┐
                                                    │         │
                                                  Return   Query DB
                                                            │
                                                          Cache result
                                                            │
                                                          Return
```

## Concurrency Handling

### Problem
Multiple concurrent withdrawal requests can cause a race condition where the balance is read, two requests pass validation, and both deduct — resulting in a negative balance.

### Solution: `SELECT FOR UPDATE`
The wallet row is locked at the database level during a transaction. Any other concurrent request attempting to modify the same wallet row must wait until the first transaction completes.

```sql
SELECT id, user_id, balance, created_at, updated_at
FROM wallets
WHERE user_id = $1
FOR UPDATE;
```

## Idempotency Strategy

**Dual-layer idempotency** prevents duplicate transactions:

1. **Redis (fast path)** — Check Redis for a cached result by idempotency key. Returns instantly if found.
2. **PostgreSQL (safety net)** — UNIQUE constraint on `transactions.idempotency_key`. Even if Redis is unavailable, the database prevents duplicates.

## Cache Strategy

| Data         | TTL    | Invalidation              |
|-------------|--------|---------------------------|
| Balance     | 5 min  | Invalidated after withdrawal |
| Idempotency | 24 hrs | TTL-based expiry          |

**Pattern**: Cache-aside (lazy loading)
- Read: Try cache first → if miss, query DB → cache result
- Write: Invalidate cache after successful mutation

## Rate Limiting

Redis-based **token bucket** algorithm:
- Implemented via atomic Lua script
- Per-IP limiting
- Configurable RPS and burst size
- Fails open (allows requests if Redis is unavailable)

## Database Schema

```
users                    wallets                    transactions
┌──────────┐            ┌──────────────┐            ┌─────────────────┐
│ id (PK)  │◄──────────│ user_id (FK) │            │ id (PK)         │
│ name     │            │ id (PK)      │            │ user_id (FK)    │
│ created_at│           │ balance      │            │ amount          │
└──────────┘            │ created_at   │            │ type            │
                        │ updated_at   │            │ status          │
                        └──────────────┘            │ idempotency_key │
                                                    │ created_at      │
                                                    └─────────────────┘
```

**Key indexes:**
- `wallets(user_id)` — Fast wallet lookup by user
- `transactions(idempotency_key)` UNIQUE — Idempotency enforcement
- `transactions(user_id)` — Transaction history queries
- `transactions(created_at)` — Time-range queries
- `wallets.balance CHECK >= 0` — Database-level overdraft prevention
