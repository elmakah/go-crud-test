project:
  name: "Go Test Assignment"
  overview: |
    This project is a simple web application built with Go (Golang) and MySQL.
    It allows users to perform CRUD (Create, Read, Update, Delete) operations
    on a 'users' table.
    The project follows a hexagonal architecture to separate concerns cleanly.

structure:
  - folder: "cmd/"
    description: "main.go - starts server and loads config"
  - folder: "config/"
    description: "config.yaml & config.go - server and database settings"
  - folder: "handler/"
    description: "user_handler.go - HTTP endpoints using proto.User"
  - folder: "service/"
    description: "user_service.go - business logic and validations using proto.User"
  - folder: "database/"
    description: "user_repo.go - SQL queries only, returns proto.User"
  - folder: "proto/"
    description: "user.proto & generated user.pb.go – Protocol Buffers definition and Go code"
  - files:
      - go.mod
      - go.sum
      - README.md

configuration:
  file: "config/config.yaml"
  content: |
    server:
      host: "127.0.0.1"
      port: 8081

    database:
      user: "root"
      password: "102631"
      host: "127.0.0.1"
      port: 3306
      name: "go_test"

api_endpoints:
  get_users:
    method: "GET"
    route: "/users"
    query_parameters:
      - "page (optional): page number, default 1"
      - "limit (optional): number of users per page, default 10"
    response_example: |
      [
        {"id": 6, "name": "Emina", "email": "emina@example.com", "age": 25},
        {"id": 2, "name": "Amra", "email": "amryy@test.com", "age": 24}
      ]
  create_user:
    method: "POST"
    route: "/users"
    request_example: |
      {
        "name": "John",
        "email": "john@test.com",
        "age": 30
      }
    response_example: '{"message": "user created"}'
  update_user:
    method: "PUT"
    route: "/users/:id"
    request_example: |
      {
        "name": "John Updated",
        "email": "johnupdated@test.com",
        "age": 31
      }
    response_example: '{"message": "user updated"}'
  delete_user:
    method: "DELETE"
    route: "/users/:id"
    response_example: '{"message": "user deleted"}'

notes:
  - "Hexagonal Architecture: database/ → all SQL queries, service/ → business logic, handler/ → HTTP endpoints, config/ → configuration"
  - "Error Handling: All errors are returned as JSON with descriptive messages."
  - "Gin-Gonic chosen for simplicity and performance over Gorilla Mux."
  - "Bonus: Pagination supported via GET /users?page=N&limit=M"
  - "Protocol Buffers: proto/user.proto used in handler/service instead of plain structs"
  - "All CRUD operations are fully functional"

testing:
  steps:
    - "Use PowerShell, Postman, or cURL to send HTTP requests."
    - "Test CRUD operations: create, read (with pagination), update, delete."
    - "Test edge cases: invalid JSON, negative age, empty fields, non-existent user ID for update/delete."

author: "Elma – for Go Test Assignment"
