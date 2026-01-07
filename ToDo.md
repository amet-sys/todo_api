todo-api/
├── internal/
│   ├── domain/
│   │   ├── structs.go          # ← структуры (User, Task и т.д.)
│   │   └── interfaces.go       # ← интерфейсы (UserRepository, TaskRepository и т.д.)
│   │
│   ├── usecase/                # бизнес-логика (Use Cases)
│   │   ├── auth/
│   │   │   ├── register.go     # RegisterUserUseCase
│   │   │   └── login.go        # LoginUserUseCase
│   │   └── task/
│   │       ├── create.go
│   │       ├── list.go
│   │       └── ...             # update, delete, get
│   │
│   └── infrastructure/         # реализации интерфейсов (внешние зависимости)
│       ├── repository/
│       │   └── postgres/       # ← реализация репозиториев
│       │       ├── user_repository.go
│       │       └── task_repository.go
│       │
│       ├── hash/
│       │   └── bcrypt_hasher.go   # ← реализация PasswordHasher
│       │
│       └── token/
│           └── jwt_service.go     # ← реализация TokenService
│
├── cmd/
│   └── server/
│       └── main.go            # DI и запуск
└── go.mod