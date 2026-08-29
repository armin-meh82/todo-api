Todo API — Go

A RESTful Todo API built with Go, Gin, PostgreSQL, and GORM.

The project implements user authentication and user-specific Todo management with a layered backend architecture.

🚀 Features

Authentication

- User registration
- User login
- Password hashing with bcrypt
- JWT-based authentication
- Authentication middleware

Todo

- Create Todo
- Get Todo by ID
- Get user's Todos
- Update Todo
- Delete Todo
- User-based Todo authorization

Validation

- Request validation
- Input validation
- Validation error responses

Architecture

- Handler Layer
- Service Layer
- Repository Layer
- Repository Interfaces
- DTOs
- Dependency Injection
- Centralized Error Handling

API Documentation

- Swagger / OpenAPI documentation

🛠️ Tech Stack

Technology| Usage
Go| Backend programming language
Gin| HTTP web framework
PostgreSQL| Relational database
GORM| ORM
JWT| Authentication
bcrypt| Password hashing
Swagger / OpenAPI| API documentation

📁 Project Structure

.
├── cmd/
│ └── ...
│
├── internal/
│ ├── auth/
│ ├── config/
│ ├── db/
│ ├── todo/
│ │ ├── dto/
│ │ ├── handler/
│ │ ├── repository/
│ │ └── service/
│ │
│ └── user/
│ ├── dto/
│ ├── handler/
│ ├── repository/
│ └── service/
│
├── models/
├── routes/
├── docs/
├── .env.example
├── go.mod
├── go.sum
└── README.md

«The exact structure may vary slightly depending on the current implementation.»

⚙️ Requirements

Before running the project, make sure you have:

- Go 1.20+
- PostgreSQL
- Git

🔧 Installation

Clone the repository:

git clone https://github.com/armin-meh82/todo-api-go-v2.git

Enter the project directory:

cd todo-api-go-v2

Install dependencies:

go mod download

🔐 Environment Variables

Create a ".env" file based on ".env.example".

Example:

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=todo_db

JWT_SECRET=your_secret_key

Do not commit your real ".env" file or sensitive credentials to GitHub.

🗄️ Database

Create a PostgreSQL database and configure its credentials in the ".env" file.

After starting the application, the required database tables are created/managed through the project's GORM configuration.

▶️ Run the Project

Run the application with:

go run ./...

The API will start on the configured server port.

📚 API Documentation

The project includes Swagger / OpenAPI documentation for the available endpoints.

After running the application, open the Swagger UI at the configured Swagger route.

The documentation can be used to test the API endpoints and inspect:

- Request parameters
- Request bodies
- Authentication
- Response bodies
- HTTP status codes

🔑 Authentication Flow

The authentication flow is:

Register
   ↓
Login
   ↓
Receive JWT
   ↓
Send JWT in Authorization header
   ↓
Access protected endpoints

Protected requests use:

Authorization: Bearer <JWT>

🏗️ Architecture

The application follows a layered architecture:

Client
  │
  ▼
Handler
  │
  ▼
Service
  │
  ▼
Repository Interface
  │
  ▼
Repository Implementation
  │
  ▼
GORM
  │
  ▼
PostgreSQL

Handler

Responsible for:

- Receiving HTTP requests
- Parsing request data
- Calling the service layer
- Returning HTTP responses

Service

Contains the application's business logic and communicates with repositories through interfaces.

Repository

Responsible for database operations through GORM.

Using an interface between the Service and Repository layers keeps the business logic independent from the database implementation and makes the project easier to test and maintain.

🛡️ Error Handling

The API provides structured error responses and uses appropriate HTTP status codes for common situations such as:

400 Bad Request
401 Unauthorized
403 Forbidden
404 Not Found
409 Conflict
500 Internal Server Error

🔒 Security

The project uses:

- bcrypt for password hashing
- JWT for authentication
- Environment variables for sensitive configuration
- Authentication middleware for protected routes
- User-level authorization for Todo resources

🧪 Testing

Automated tests are not currently implemented in this version of the project.

Testing is planned as a future improvement.

🔮 Future Improvements

Possible future improvements include:

- Automated unit and integration tests
- Docker / Docker Compose
- Redis
- Improved logging
- Rate limiting
- CI/CD
- Additional API features

👨‍💻 Author

Armin Sadeghzadeh

Backend Developer — Go / Node.js

GitHub:
https://github.com/armin-meh82
