# API Testing Examples

## Database Setup

Before testing, make sure you have MySQL running and create the database:

```sql
CREATE DATABASE golang_restsec;
```

Update your `.env` file with your MySQL credentials.

## Using curl commands to test the API

### 1. Health Check
```bash
curl http://localhost:8080/health
```

## User Management

### 2. Get All Users (with pagination)
```bash
curl "http://localhost:8080/api/v1/users?page=1&page_size=10"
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

### 4. Get User by ID (includes addresses)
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

## Address Management

### 7. Create Address for User
```bash
curl -X POST http://localhost:8080/api/v1/addresses \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "type": "home",
    "street": "123 Main Street",
    "city": "New York",
    "state": "NY",
    "zip_code": "10001",
    "country": "USA",
    "is_default": true
  }'
```

### 8. Get All Addresses (with pagination)
```bash
curl "http://localhost:8080/api/v1/addresses?page=1&page_size=10"
```

### 9. Get Address by ID
```bash
curl http://localhost:8080/api/v1/addresses/1
```

### 10. Get All Addresses for a User
```bash
curl http://localhost:8080/api/v1/users/1/addresses
```

### 11. Get Default Address for User
```bash
curl http://localhost:8080/api/v1/users/1/addresses/default
```

### 12. Update Address
```bash
curl -X PUT http://localhost:8080/api/v1/addresses/1 \
  -H "Content-Type: application/json" \
  -d '{
    "type": "work",
    "street": "456 Business Ave",
    "city": "New York",
    "state": "NY",
    "zip_code": "10002",
    "country": "USA",
    "is_default": false
  }'
```

### 13. Set Address as Default
```bash
curl -X PUT http://localhost:8080/api/v1/users/1/addresses/2/default
```

### 14. Delete Address
```bash
curl -X DELETE http://localhost:8080/api/v1/addresses/1
```

## Expected Response Formats

### Success Response (Single Item)
```json
{
  "status": "success",
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-01T12:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z",
    "addresses": [
      {
        "id": 1,
        "user_id": 1,
        "type": "home",
        "street": "123 Main Street",
        "city": "New York",
        "state": "NY",
        "zip_code": "10001",
        "country": "USA",
        "is_default": true,
        "created_at": "2024-01-01T12:00:00Z",
        "updated_at": "2024-01-01T12:00:00Z"
      }
    ]
  }
}
```

### Success Response (List with Pagination)
```json
{
  "status": "success",
  "data": [...],
  "pagination": {
    "page": 1,
    "page_size": 10,
    "total": 25,
    "total_pages": 3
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

## Address Types
Valid address types:
- `home`
- `work`
- `shipping`
- `billing`

## Testing Workflow

1. Create a user
2. Create multiple addresses for the user
3. Set one as default
4. Test pagination with multiple users/addresses
5. Test validation errors (invalid email, missing fields, etc.)
6. Test relationships (user with addresses)