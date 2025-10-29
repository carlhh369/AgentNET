# Worker Registration API

This document describes the Worker Registration API endpoints.

## Overview

The Worker Registration module allows workers to register with the Orchestrator and receive authentication credentials for establishing connections.

## Endpoints

### 1. Register Worker

Register a new worker with the Orchestrator.

**Endpoint:** `POST /api/workers/register`

**Request Body:**
```json
{
  "account_id": "account-123",
  "capabilities": {
    "tags": ["python", "data-processing", "ml"],
    "description": "Python worker with ML capabilities",
    "custom_attributes": {
      "gpu": true,
      "memory_gb": 16
    }
  },
  "metadata": {
    "version": "1.0.0",
    "region": "us-west-2"
  }
}
```

**Response:** `201 Created`
```json
{
  "worker_id": "550e8400-e29b-41d4-a716-446655440000",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "connection_endpoint": "ws://localhost:8080/ws/workers",
  "registered_at": "2024-01-15T10:30:00Z"
}
```

**Error Responses:**
- `400 Bad Request` - Invalid request format or missing required fields
- `500 Internal Server Error` - Server error during registration

### 2. Update Worker Capabilities

Update the capabilities of an existing worker.

**Endpoint:** `PUT /api/workers/:workerId/capabilities`

**Request Body:**
```json
{
  "tags": ["python", "data-processing", "ml", "nlp"],
  "description": "Updated Python worker with NLP capabilities",
  "custom_attributes": {
    "gpu": true,
    "memory_gb": 32
  }
}
```

**Response:** `200 OK`
```json
{
  "message": "Capabilities updated successfully",
  "worker_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Error Responses:**
- `400 Bad Request` - Invalid request format or missing required fields
- `404 Not Found` - Worker not found
- `500 Internal Server Error` - Server error during update

## Authentication

After registration, workers receive a JWT token that must be used for:
1. Establishing WebSocket connections
2. Authenticating API requests

The token should be included in the `Authorization` header:
```
Authorization: Bearer <token>
```

## JWT Token

The JWT token contains the following claims:
- `worker_id`: Unique identifier for the worker
- `exp`: Token expiration time (default: 30 days)
- `iat`: Token issued at time
- `nbf`: Token not valid before time

## Example Usage

### Using cURL

**Register a worker:**
```bash
curl -X POST http://localhost:8080/api/workers/register \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": "account-123",
    "capabilities": {
      "tags": ["python", "data-processing"],
      "description": "Python data processing worker"
    }
  }'
```

**Update capabilities:**
```bash
curl -X PUT http://localhost:8080/api/workers/550e8400-e29b-41d4-a716-446655440000/capabilities \
  -H "Content-Type: application/json" \
  -d '{
    "tags": ["python", "data-processing", "ml"],
    "description": "Updated worker with ML capabilities"
  }'
```

### Using Python

```python
import requests

# Register worker
response = requests.post(
    "http://localhost:8080/api/workers/register",
    json={
        "account_id": "account-123",
        "capabilities": {
            "tags": ["python", "data-processing"],
            "description": "Python data processing worker"
        }
    }
)

registration = response.json()
worker_id = registration["worker_id"]
token = registration["token"]
connection_endpoint = registration["connection_endpoint"]

print(f"Worker registered: {worker_id}")
print(f"Token: {token}")
print(f"Connect to: {connection_endpoint}")
```

## Configuration

The Worker Registration module can be configured via `config/config.yaml`:

```yaml
jwt:
  secret: "your-secret-key"  # Change in production
  expiration: 720  # Token expiration in hours (30 days)

server:
  host: "0.0.0.0"
  port: 8080
```

## Security Considerations

1. **JWT Secret**: Always use a strong, randomly generated secret in production
2. **HTTPS**: Use HTTPS in production to protect tokens in transit
3. **Token Expiration**: Tokens expire after the configured period (default: 30 days)
4. **Token Storage**: Workers should securely store their tokens

## Related Documentation

- [Worker SDK Documentation](./WORKER_SDK.md) (to be implemented)
- [WebSocket Connection API](./WEBSOCKET_API.md) (to be implemented)
