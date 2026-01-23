project:
  name: "Go CRUD Test Assignment"
  description: >
    REST API built with Go (Golang) and MySQL that provides full CRUD
    (Create, Read, Update, Delete) functionality for managing users.
    The project demonstrates clean architecture, pagination, configuration
    management, validation, Protocol Buffers usage, and testing.

structure:
  - path: cmd/
    description: Application entry point
  - path: config/
    description: Configuration loader using Viper and example config file
  - path: database/
    description: MySQL repository implementation (SQL only)
  - path: errors/
    description: Application-level error definitions
  - path: internal/user/
    description: >
      User domain logic including handlers, service layer,
      repository interface, and tests
  - path: internal/middleware/
    description: CORS and request ID middleware
  - path: internal/logger/
    description: Structured application logger
  - path: migrations/
    description: SQL database migration files
  - path: proto/
    description: Protocol Buffers definition and generated Go code
  - path: tests/
    description: Integration tests (build-tagged)

architecture:
  handler_layer: Handles HTTP requests and responses using Gin
  service_layer: Business logic, validation, pagination
  repository_layer: Database access and SQL queries only
  proto_layer: proto.User used as core data structure

configuration:
  loader: Viper
  example_file: config/config.yaml.example
  example_content:
    server:
      address: "127.0.0.1"
      port: 8080
    database:
      host: "127.0.0.1"
      port: 3306
      user: "root"
      password: ""
      name: "go_crud_test"
  notes:
    - Real configuration files are not committed to Git
    - Environment variables or local config files are used

database:
  name: go_crud_test
  migration_file: migrations/001_create_users_table.sql
  setup_steps:
    - step: Create database
      sql: "CREATE DATABASE go_crud_test;"
    - step: Create users table
      command: "mysql -u root -p go_crud_test < migrations/001_create_users_table.sql"

api_endpoints:
  create_user:
    method: POST
    route: /users
    request:
      name: "John"
      email: "john@test.com"
      age: 30
    response:
      message: "user created"

  list_users:
    method: GET
    route: /users
    query_params:
      page: default 1
      limit: default 10
    response_example:
      data:
        - id: 1
          name: "Elma"
          email: "elma@test.com"
          age: 25
      page: 1
      limit: 10
      total: 3
      total_pages: 1

  get_user:
    method: GET
    route: /users/:id
    response:
      id: 1
      name: "Elma"
      email: "elma@test.com"
      age: 25

  update_user:
    method: PUT
    route: /users/:id
    request:
      name: "Elma Updated"
      email: "elma.updated@test.com"
      age: 26
    response:
      message: "user updated"

  delete_user:
    method: DELETE
    route: /users/:id
    response:
      message: "user deleted"

validation_and_errors:
  handled_in: service layer
  rules:
    - email must be valid
    - age must be between 1 and 150
    - required fields must not be empty
  error_codes:
    - 400: Invalid input
    - 404: Resource not found
    - 500: Internal server error (generic message)

pagination:
  supported: true
  parameters:
    - page
    - limit
  response_fields:
    - total
    - total_pages

protocol_buffers:
  definition_file: proto/user.proto
  generated_code: proto/user.pb.go
  usage:
    - proto.User used in service layer
    - proto.User used in repository layer
  purpose:
    - Consistent data structure
    - Preparation for future gRPC or inter-service communication

testing:
  unit_tests:
    location:
      - internal/user/service_test.go
      - internal/user/handler_test.go
    run_command: "go test ./..."
  integration_tests:
    location: tests/integration_test.go
    run_command: "go test -tags=integration ./tests"
    notes:
      - Requires running database
      - Separated using build tags

running_application:
  command: "go run ./cmd"
  address: "http://127.0.0.1:8080"

summary:
  features:
    - Full CRUD operations
    - Pagination
    - Clean layered architecture
    - Protocol Buffers usage
    - Configuration management
    - Unit and handler tests
    - SQL migration file

author: "Elma – Go CRUD Test Assignment"
