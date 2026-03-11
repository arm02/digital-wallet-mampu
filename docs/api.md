# API Reference

## Authentication

All wallet endpoints require the `X-API-Key` header:

```
X-API-Key: your-secret-api-key
```

Requests without a valid API key receive `401 Unauthorized`.

---

## Endpoints

### POST /wallet/withdraw

Withdraw an amount from a user's wallet.

**Headers:**

| Header | Required | Description |
|--------|----------|-------------|
| `X-API-Key` | Yes | API authentication key |
| `Idempotency-Key` | Yes | Unique key to prevent duplicate transactions |
| `Content-Type` | Yes | `application/json` |

**Request Body:**

```json
{
  "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
  "amount": 10000
}
```

| Field | Type | Description |
|-------|------|-------------|
| `user_id` | string (UUID) | The user's unique identifier |
| `amount` | integer | Amount to withdraw (must be > 0) |

**Success Response (200):**

```json
{
  "success": true,
  "data": {
    "transaction_id": "550e8400-e29b-41d4-a716-446655440000",
    "balance": 90000
  }
}
```

**Duplicate Request Response (409):**

If the same `Idempotency-Key` is sent again, the original result is returned with `409 Conflict`:

```json
{
  "success": true,
  "data": {
    "transaction_id": "550e8400-e29b-41d4-a716-446655440000",
    "balance": 90000
  }
}
```

**Error Responses:**

| Status | Condition |
|--------|-----------|
| 400 | Missing Idempotency-Key, invalid body, or invalid UUID |
| 401 | Missing or invalid API key |
| 404 | Wallet not found |
| 422 | Insufficient balance |
| 429 | Rate limit exceeded |
| 500 | Internal server error |

---

### GET /wallet/balance

Retrieve the current wallet balance (Redis-cached).

**Headers:**

| Header | Required | Description |
|--------|----------|-------------|
| `X-API-Key` | Yes | API authentication key |

**Query Parameters:**

| Parameter | Required | Description |
|-----------|----------|-------------|
| `user_id` | Yes | User UUID |

**Example:**

```
GET /wallet/balance?user_id=a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11
```

**Success Response (200):**

```json
{
  "success": true,
  "data": {
    "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
    "balance": 90000
  }
}
```

**Error Responses:**

| Status | Condition |
|--------|-----------|
| 400 | Missing or invalid user_id |
| 401 | Missing or invalid API key |
| 404 | Wallet not found |
| 429 | Rate limit exceeded |
| 500 | Internal server error |

---

### GET /health

Health check endpoint (no authentication required).

**Response (200):**

```json
{
  "status": "ok"
}
```

---

## Error Format

All errors follow a consistent format:

```json
{
  "success": false,
  "error": {
    "code": 422,
    "message": "insufficient balance"
  }
}
```

---

## Rate Limiting

- Algorithm: Token bucket (Redis-based)
- Default: 10 requests/second, burst of 20
- Scope: Per client IP
- Response on limit: `429 Too Many Requests`

```json
{
  "success": false,
  "error": {
    "code": 429,
    "message": "rate limit exceeded, please try again later"
  }
}
```

---

## Example cURL Commands

### Withdraw

```bash
curl -X POST http://localhost:8080/wallet/withdraw \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-secret-api-key" \
  -H "Idempotency-Key: unique-key-001" \
  -d '{
    "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
    "amount": 10000
  }'
```

### Balance

```bash
curl http://localhost:8080/wallet/balance?user_id=a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11 \
  -H "X-API-Key: your-secret-api-key"
```

### Health

```bash
curl http://localhost:8080/health
```
