# Authentication and Authorization

This document describes the authentication and authorization implementation for the Decentralized Agent Scheduler platform.

## Overview

The platform implements JWT-based authentication with role-based access control (RBAC) to secure API endpoints and ensure proper authorization for users and workers.

## Components

### 1. JWT Service

The JWT service handles token generation and validation for both users and workers.

**Location**: `internal/service/jwt_service.go`

**Features**:
- Separate token generation for users and workers
- Token type validation (user vs worker)
- Role-based claims for users
- Configurable token expiration

**Token Types**:
- **User Tokens**: Include user ID, role, and type="user"
- **Worker Tokens**: Include worker ID and type="worker"

**Configuration**:
```yaml
jwt:
  secret: "change-me-in-production"  # JWT signing secret
  expiration: 720  # Token expiration in hours (30 days)
```

### 2. Authentication Middleware

The authentication middleware validates JWT tokens and sets authentication context.

**Location**: `internal/handler/auth_middleware.go`

**Middleware Functions**:

#### UserAuthMiddleware
- Validates user JWT tokens
- Sets `user_id`, `user_role`, and `auth_type` in context
- Returns 401 Unauthorized for invalid tokens

#### WorkerAuthMiddleware
- Validates worker JWT tokens
- Sets `worker_id` and `auth_type` in context
- Returns 401 Unauthorized for invalid tokens

#### RequireRole
- Checks if authenticated user has required role
- Supports multiple role requirements
- Returns 403 Forbidden for insufficient permissions

#### OptionalAuth
- Validates authentication if provided
- Continues without authentication if not provided
- Useful for endpoints that work with or without auth

### 3. User Roles

**Location**: `internal/domain/models.go`

**Roles**:
- `admin`: Full access to all resources and admin endpoints
- `user`: Standard user access to own resources

**Role Assignment**:
- Default role is `user` for new registrations
- Admin role must be explicitly assigned during registration

### 4. Auth Service

The auth service handles user registration and login.

**Location**: `internal/service/auth_service.go`

**Features**:
- User registration with role assignment
- User login with token generation
- Account ID-based user identification

### 5. Protected Endpoints

All API endpoints are now protected with appropriate authentication:

#### Public Endpoints
- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User login
- `POST /api/workers/register` - Worker registration
- `GET /health` - Health check

#### User-Protected Endpoints (require user authentication)
- `POST /api/tasks` - Submit task
- `GET /api/tasks/:taskId` - Get task (own tasks only, unless admin)
- `POST /api/tasks/:taskId/cancel` - Cancel task
- `POST /api/scheduled-tasks` - Create scheduled task
- `GET /api/scheduled-tasks` - List scheduled tasks (own tasks only)
- `GET /api/scheduled-tasks/:id` - Get scheduled task (own tasks only, unless admin)
- `PUT /api/scheduled-tasks/:id` - Update scheduled task (own tasks only, unless admin)
- `DELETE /api/scheduled-tasks/:id` - Delete scheduled task
- `POST /api/scheduled-tasks/:id/enable` - Enable scheduled task
- `POST /api/scheduled-tasks/:id/disable` - Disable scheduled task
- `GET /api/users/:userId/account` - Get user account (own account only)

#### Worker-Protected Endpoints (require worker authentication)
- `PUT /api/workers/:workerId/capabilities` - Update capabilities (own worker only)
- `PUT /api/workers/:workerId/state` - Update state
- `POST /api/workers/:workerId/state/refresh` - Refresh state
- `GET /api/workers/:workerId/account` - Get worker account (own worker only)

#### Optional Auth Endpoints
- `GET /api/workers/available` - Get available workers
- `GET /api/workers/status/:status` - Get workers by status
- `GET /api/workers/:workerId/state` - Get worker state

#### Admin-Only Endpoints (require admin role)
- `GET /api/admin/workers` - View all workers
- `GET /api/admin/tasks` - View all tasks

## Usage Examples

### 1. User Registration

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": "user@example.com",
    "role": "user"
  }'
```

Response:
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "role": "user",
  "registered_at": "2025-10-29T10:00:00Z"
}
```

### 2. User Login

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "550e8400-e29b-41d4-a716-446655440000"
  }'
```

Response:
```json
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "role": "user"
}
```

### 3. Submit Task (Authenticated)

```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d '{
    "template_id": "data-processing",
    "parameters": {
      "input": "data.csv"
    }
  }'
```

### 4. Worker Registration

```bash
curl -X POST http://localhost:8080/api/workers/register \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": "worker@example.com",
    "capabilities": {
      "tags": ["python", "data-processing"],
      "description": "Python data processing worker"
    }
  }'
```

Response:
```json
{
  "worker_id": "660e8400-e29b-41d4-a716-446655440000",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "connection_endpoint": "ws://localhost:8080/ws/workers",
  "registered_at": "2025-10-29T10:00:00Z"
}
```

### 5. Update Worker Capabilities (Authenticated)

```bash
curl -X PUT http://localhost:8080/api/workers/660e8400-e29b-41d4-a716-446655440000/capabilities \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d '{
    "tags": ["python", "data-processing", "ml"],
    "description": "Python data processing and ML worker"
  }'
```

## Permission Verification

### User Permissions

Users can only access their own resources:
- Tasks they submitted
- Scheduled tasks they created
- Their own account information

Admin users can access all resources.

### Worker Permissions

Workers can only:
- Update their own capabilities
- Update their own state
- Access their own account information

## Security Best Practices

1. **Token Storage**: Store JWT tokens securely on the client side (e.g., httpOnly cookies or secure storage)

2. **Token Expiration**: Tokens expire after the configured duration (default: 30 days). Implement token refresh if needed.

3. **Secret Management**: Change the JWT secret in production and store it securely (environment variable or secrets manager)

4. **HTTPS**: Always use HTTPS in production to protect tokens in transit

5. **Role Assignment**: Carefully control admin role assignment. Only trusted users should have admin access.

6. **Token Validation**: All protected endpoints validate tokens and verify permissions before processing requests

## Error Responses

### 401 Unauthorized
Returned when:
- No Authorization header is provided
- Invalid or expired token
- Token type mismatch (user token for worker endpoint or vice versa)

```json
{
  "error": "Unauthorized",
  "message": "Invalid or expired token"
}
```

### 403 Forbidden
Returned when:
- User tries to access another user's resources
- User lacks required role for admin endpoints
- Worker tries to modify another worker's data

```json
{
  "error": "Forbidden",
  "message": "You can only access your own resources"
}
```

## Database Schema

### Users Table

```sql
CREATE TABLE users (
    id VARCHAR(255) PRIMARY KEY,
    account_id VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'user',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);

CREATE INDEX idx_users_account_id ON users(account_id);
```

## Migration

The authentication system is backward compatible. Existing deployments will:
1. Automatically add the `role` column to the users table
2. Default existing users to the `user` role
3. Continue to work with existing worker tokens

## Testing

To test the authentication system:

1. Register a user
2. Use the returned token for authenticated requests
3. Try accessing resources without authentication (should fail)
4. Try accessing another user's resources (should fail)
5. Register an admin user and test admin endpoints

## Future Enhancements

Potential improvements for the authentication system:

1. **Token Refresh**: Implement refresh tokens for long-lived sessions
2. **OAuth Integration**: Support OAuth providers (Google, GitHub, etc.)
3. **API Keys**: Support API key authentication for programmatic access
4. **Rate Limiting**: Add rate limiting per user/worker
5. **Audit Logging**: Enhanced audit logging for authentication events
6. **Multi-Factor Authentication**: Add MFA support for sensitive operations
7. **Password Authentication**: Add password-based authentication for users
8. **Session Management**: Track active sessions and support logout
