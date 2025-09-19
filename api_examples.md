# API Testing Examples

## Using curl commands to test the API

### 1. Health Check
```bash
curl http://localhost:8080/health
```

### 2. Get All Users
```bash
curl http://localhost:8080/api/v1/users
```

### 3. Create a New User
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'
```

### 4. Get User by ID
```bash
curl http://localhost:8080/api/v1/users/1
```

### 5. Update User
```bash
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Smith",
    "email": "johnsmith@example.com"
  }'
```

### 6. Delete User
```bash
curl -X DELETE http://localhost:8080/api/v1/users/1
```

## Expected Response Format

### Success Response
```json
{
  "status": "success",
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-01T12:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z"
  }
}
```

### Error Response
```json
{
  "status": "error",
  "message": "User not found"
}
```