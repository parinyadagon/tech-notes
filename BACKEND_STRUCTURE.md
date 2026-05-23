# Backend Structure

```
blogg/ (Backend)
├── cmd/
│   ├── main.go                          # Entry point, wiring/DI
│   └── server/                          # (empty)
│
├── config/
│   ├── config.go                        # Load env variables
│   └── connection.go                    # DB connection setup
│
├── internal/
│   ├── core/                            # Business logic (framework-agnostic)
│   │   ├── domain/
│   │   │   ├── auth.go                  # User entity, Auth DTOs, domain errors
│   │   │   └── article.go                  # Article entity, Article DTOs
│   │   ├── port/
│   │   │   ├── auth.go                  # AuthService & AuthRepository interfaces
│   │   │   └── article.go                  # ArticleService & ArticleRepository interfaces
│   │   └── service/
│   │       ├── auth_service.go          # Auth business logic
│   │       ├── auth_service_test.go     # Unit tests (go:build unit)
│   │       └── article_service.go          # Article business logic
│   │
│   └── adapters/
│       ├── driving/                     # Inbound adapters (trigger app)
│       │   └── http/
│       │       ├── router.go            # Echo route definitions
│       │       ├── auth_handler.go      # Auth HTTP handlers
│       │       ├── auth_handler_test.go
│       │       ├── article_handler.go      # Article HTTP handlers
│       │       ├── httphelper/
│       │       │   ├── http_response.go # Standardized JSON response
│       │       │   └── http_error.go    # Error mapping helpers
│       │       ├── middleware/
│       │       │   └── auth_middleware.go  # JWT auth middleware
│       │       └── integration/
│       │           └── auth_integration_test.go
│       │
│       └── driven/                      # Outbound adapters (called by app)
│           └── mysql/
│               ├── auth_repository.go   # MySQL impl of AuthRepository
│               ├── article_repository.go   # MySQL impl of ArticleRepository
│               ├── category_repository.go
│               └── integration/
│                   ├── setup.go                             # TestDatabase helper (testcontainers)
│                   └── auth_repository_integration_test.go
│
├── mocks/
│   └── mocks.go                         # Auto-generated mocks (mockery)
│
└── utils/
    ├── errs/
    │   └── errs.go                      # AppError, errs.New()
    ├── hasher/
    │   └── hasher.go                    # Argon2 password hashing
    └── jwt/
        └── jwt.go                       # JWT sign/verify (HS256)
```

## Dependency Flow

```
HTTP Handlers (driving)
    └── Service (core) via Port interfaces
            └── MySQL Repositories (driven)
```

Dependencies point inward — `core/` รู้จักแค่ domain และ port interfaces เท่านั้น ไม่รู้จัก adapters เลย
