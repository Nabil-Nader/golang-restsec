# Golang REST API Project

A simple, well-structured REST API built with Go and Gin framework following MVC architecture pattern. This project serves as a learning foundation for Go backend development.

## 🚀 Features

- **RESTful API** - Complete CRUD operations for user management
- **MVC Architecture** - Clean separation of concerns
- **Gin Framework** - Fast and lightweight HTTP web framework
- **JSON API** - Structured JSON responses with proper status codes
- **Input Validation** - Request body validation with error handling
- **CORS Support** - Cross-Origin Resource Sharing enabled
- **Environment Configuration** - Configurable via environment variables
- **In-Memory Storage** - Simple data persistence for learning purposes

## 📁 Project Structure

```
golang-restsec/
├── main.go                    # Application entry point
├── go.mod                     # Go module dependencies
├── go.sum                     # Dependency checksums
├── README.md                  # Project documentation
├── api_examples.md            # API testing examples
├── config/
│   └── config.go             # Configuration management
├── controllers/
│   └── user_controller.go    # HTTP request handlers (Controller layer)
├── models/
│   └── user.go              # Data structures & business logic (Model layer)
├── routes/
│   └── routes.go            # API route definitions (Router layer)
└── middleware/
    └── cors.go              # CORS middleware
```

## 🛠️ Technologies Used

- **Go 1.23.4** - Programming language
- **Gin** - HTTP web framework
- **JSON** - Data interchange format

## 📋 Prerequisites

- Go 1.19 or higher installed
- Basic understanding of REST APIs
- Terminal/Command line access

## ⚡ Quick Start

### 1. Clone or Create Project
```bash
mkdir golang-restsec
cd golang-restsec
```

### 2. Initialize Go Module
```bash
go mod init golang-restsec
```

### 3. Install Dependencies
```bash
go get github.com/gin-gonic/gin
```

### 4. Run the Application
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## 🔧 Configuration

The application can be configured using environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `ENV` | `development` | Environment mode |

### Example:
```bash
export PORT=3000
export ENV=production
go run main.go
```

## 📡 API Endpoints

### Base URL: `http://localhost:8080`

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/api/v1/users` | Get all users |
| GET | `/api/v1/users/:id` | Get user by ID |
| POST | `/api/v1/users` | Create new user |
| PUT | `/api/v1/users/:id` | Update user |
| DELETE | `/api/v1/users/:id` | Delete user |

## 🧪 API Testing Examples

### Health Check
```bash
curl http://localhost:8080/health
```

### Get All Users
```bash
curl http://localhost:8080/api/v1/users
```

### Create a New User
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com"
  }'
```

### Get User by ID
```bash
curl http://localhost:8080/api/v1/users/1
```

### Update User
```bash
curl -X PUT http://localhost:8080/api/v1/users/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Smith",
    "email": "johnsmith@example.com"
  }'
```

### Delete User
```bash
curl -X DELETE http://localhost:8080/api/v1/users/1
```

## 📊 Response Format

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

## 🏗️ MVC Architecture Explained

### Models (`models/`)
- Define data structures and business logic
- Handle data validation and manipulation
- In this project: User struct and CRUD operations

### Controllers (`controllers/`)
- Handle HTTP requests and responses
- Process input data and call appropriate models
- Return JSON responses with proper status codes

### Routes (`routes/`)
- Define API endpoints and HTTP methods
- Map URLs to controller functions
- Group related routes together

### Middleware (`middleware/`)
- Handle cross-cutting concerns (CORS, authentication, logging)
- Process requests before they reach controllers
- Can modify requests/responses

## 🚀 Development Workflow

### Adding New Features

1. **Create Model** - Define data structure in `models/`
2. **Create Controller** - Add business logic in `controllers/`
3. **Add Routes** - Define endpoints in `routes/`
4. **Test API** - Use curl or Postman to test

### Example: Adding a Product Model

1. Create `models/product.go`
2. Create `controllers/product_controller.go`
3. Add product routes in `routes/routes.go`
4. Test the new endpoints

## 🔍 Code Quality

- **Error Handling** - Proper error responses with HTTP status codes
- **Input Validation** - JSON binding with validation tags
- **Code Organization** - Clear separation of concerns
- **Consistent Naming** - Following Go conventions

## 🚧 Future Enhancements

- [ ] Database integration (PostgreSQL/MySQL)
- [ ] Authentication & Authorization (JWT)
- [ ] Request logging middleware
- [ ] Unit tests
- [ ] Docker containerization
- [ ] API documentation with Swagger
- [ ] Rate limiting
- [ ] Pagination for list endpoints

## 🤝 Contributing

1. Fork the project
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is open source and available under the [MIT License](LICENSE).

## 📚 Learning Resources

- [Go Official Documentation](https://golang.org/doc/)
- [Gin Framework Documentation](https://gin-gonic.com/docs/)
- [REST API Best Practices](https://restfulapi.net/)
- [Go by Example](https://gobyexample.com/)

## 🆘 Troubleshooting

### Common Issues

**Port already in use:**
```bash
# Kill process using port 8080
lsof -ti:8080 | xargs kill -9
```

**Module not found:**
```bash
go mod tidy
```

**CORS issues:**
- Check if CORS middleware is properly configured
- Verify allowed origins in `middleware/cors.go`

---

**Happy Coding! 🎉**

Built with ❤️ using Go and Gin Framework