package domain

type UserRepository interface {
	SaveUser(user User) (int, error)

	CheckEmail(email string) bool

	GetUser(email string) (User, error)

	UpdateUser(user User) error

	DeleteUser(email string) error
}

type TaskRepository interface {
	SaveTask(Task) error

	GetTasks(userId int) ([]Task, error)

	GetTask(userId, taskId int) (Task, error)

	UpdateTask(task Task) error

	DeleteTask(taskId, userId int) error
}

type TokenRepository interface {
	SetTokenData(token, name, email, iconPath string, userId int) error

	UpdateTokenData(token, name, email, iconPath string) error

	DeleteToken(token string) error

	GetTokenData(token string) (UserData, error)
}

type PasswordHasher interface {
	Hash(password string) string

	// Проверка корректности введенного пароля с существующим
	Verify(plainPassword, hashedPassword string) bool
}

type TokenService interface {
	GenerateToken(user User) (string, error)

	ValidateToken(tokenString string) (map[string]interface{}, error)
}
