go run cmd/service/main.go


http://localhost:8080


-------------------------------------------
Register                                                                     
POST /api/auth/register
{
  "username": "example",
  "email": "example@example.com",
  "password": "12345678"
}
--------------------------------------------                                         Authorization             Bearer YOUR_TOKEN
Login
POST /api/auth/login
{
  "email": "armin@example.com",
  "password": "12345678"
}
-------------------------------------------
Create Todo
POST /api/todos
{
  "title": "Learn Go",
  "description": "Build Todo API"
}
-------------------------------------------
Get Todos
GET /api/todos
------------------------------------------
Update
PATCH /api/todos/id
{
  "completed": true
}
-------------------------------------------
Delete
DELETE /api/todos/id


