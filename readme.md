# Todo API GO

A production-oriented RESTful Todo API built with Go, Gin, GORM, PostgreSQL, JWT authentication and Swagger.

## Features

- User registration
- User login
- Password hashing with bcrypt
- JWT authentication
- JWT authentication middleware
- User-owned Todo management
- Authorization for Todo resources
- CRUD operations for Todos
- Request validation
- Centralized error handling
- Repository pattern
- Repository interfaces
- Service layer
- Response DTOs
- Context propagation to repositories
- PostgreSQL with GORM
- Swagger API documentation
- Environment-based configuration

## Tech Stack

- Go
- Gin
- GORM
- PostgreSQL
- JWT
- bcrypt
- Swagger




HTTP Request
     ↓
Middleware
     ↓
Handler
     ↓
Service
     ↓
Repository
     ↓
GORM
     ↓
PostgreSQL



The API will be available at:

http://localhost:8080
Swagger

Swagger UI:

http://localhost:8080/swagger/index.html

Swagger provides interactive documentation for all API endpoints.

Example Flow
Register
   ↓
Login
   ↓
Receive JWT
   ↓
Authorize Request
   ↓
JWT Middleware
   ↓
Todo Handler
   ↓
Todo Service
   ↓
Todo Repository
   ↓
PostgreSQL
Error Handling

The API uses centralized application errors for common cases such as:

Unauthorized
Forbidden
Not Found
Conflict
Bad Request
Security
Passwords are stored using bcrypt hashes.
JWT is used for authentication.
JWT secret is loaded from environment variables.
Protected endpoints require authentication.
Users cannot access another user's Todos.
Sensitive environment variables are excluded from Git.
Future Improvements


Author

Ali sadeghzadeh

GitHub:

https://github.com/armin-meh82