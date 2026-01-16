package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
	handlers "todo_api/internal/http"
	"todo_api/internal/infrastructure/database"
	"todo_api/internal/infrastructure/hash"
	"todo_api/internal/infrastructure/repository/mysql"
	local_redis "todo_api/internal/infrastructure/repository/redis"
	"todo_api/internal/infrastructure/token"
	"todo_api/internal/usecase/auth"
	"todo_api/internal/usecase/task"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

var (
	router   *gin.Engine
	mysql_db *sql.DB
	redis_db *redis.Client
)

func main() {
	router = gin.Default()

	router.Use(CustomLogger())

	gin.SetMode(gin.ReleaseMode)

	mysql_url := os.Getenv("MYSQL_DATABASE_URL")
	redis_url := os.Getenv("REDIS_DATABASE_URL")
	redis_user := os.Getenv("REDIS_USER")
	redis_user_password := os.Getenv("REDIS_USER_PASSWORD")
	jwt_secret := os.Getenv("JWT_SECRET")

	mysql_db = database.ConnectMySQLDB(mysql_url)
	redis_db = database.ConnectRedisDB(redis_url, redis_user, redis_user_password)

	user_sql_repo := mysql.NewMySqlRepository(mysql_db)
	task_sql_repo := mysql.NewMySqlTaskRepository(mysql_db)
	redis_repo := local_redis.NewRedisRepository(redis_db)
	hasher := hash.NewHasher()
	tokenizer := token.NewTokenizer(jwt_secret)

	login := auth.NewLoginUseCase(user_sql_repo, redis_repo, hasher, tokenizer)
	reg := auth.NewRegistrationUseCase(user_sql_repo, redis_repo, hasher, tokenizer)
	authed := auth.NewAuthedUseCase(redis_repo, user_sql_repo)
	task := task.NewCreateTaskUseCase(task_sql_repo)

	h := handlers.HandlersInit(*login, *reg, *authed, *task)

	// Получаем пути ко всем html
	paths, _ := FindFilesWalkDir()
	router.LoadHTMLFiles(paths...)
	router.Static("/avatars", "./avatars")

	router.GET("/", h.Home)

	router.GET("/login", h.Login)
	router.POST("/login", h.Login)

	router.GET("/registration", h.Registration)
	router.POST("/registration", h.Registration)

	authGroup := router.Group("/")

	authGroup.Use(h.AuthMiddleware([]byte(jwt_secret)))
	{
		authGroup.GET("/logout", h.Logout)
		authGroup.POST("/set-user-icon/:email", h.UpdateIcon)

		authGroup.GET("/create-task", h.CreateTask)
		authGroup.POST("/create-task", h.CreateTask)

		authGroup.POST("/delete-task/:userId/:taskId", h.DeleteTask)

		authGroup.GET("/update-task/:userId/:taskId", h.UpdateTask)
		authGroup.POST("/update-task/:userId/:taskId", h.UpdateTask)

		authGroup.POST("/update-task-status/:userId/:taskId", h.UpdateTaskFlag)
	}

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("can't start server on 8080: %s", err)
	}
}

// Получаем все названия и расположение html документов
func FindFilesWalkDir() ([]string, error) {
	root := filepath.Join("./templates")
	pattern := "*.html"

	var paths []string

	// Рекурсивно обходим директорию
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("ошибка доступа к пути %s: %v", path, err)
		}

		// Пропускаем директории
		if d.IsDir() {
			return nil
		}

		// Проверяем совпадение с шаблоном
		matched, err := filepath.Match(pattern, filepath.Base(path))
		if err != nil {
			return fmt.Errorf("ошибка проверки шаблона для %s: %v", path, err)
		}

		if matched {
			// Читаем содержимое файла
			_, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("ошибка чтения файла %s: %v", path, err)
			}

			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("ошибка обхода директории: %v", err)
	}
	return paths, nil
}

func CustomLogger() gin.HandlerFunc {
	return gin.LoggerWithConfig(gin.LoggerConfig{
		Formatter: func(param gin.LogFormatterParams) string {
			var statusColor, methodColor, resetColor string
			if param.IsOutputColor() {
				statusColor = param.StatusCodeColor()
				methodColor = param.MethodColor()
				resetColor = param.ResetColor()
			}

			if param.Latency > time.Minute {
				param.Latency = param.Latency.Truncate(time.Second)
			}

			return fmt.Sprintf("%s %3d %s| %13v | %15s |%s %-7s %s %#v\n%s",
				statusColor, param.StatusCode, resetColor,
				param.Latency,
				param.ClientIP,
				methodColor, param.Method, resetColor,
				param.Path,
				param.ErrorMessage,
			)
		},
		Output: gin.DefaultWriter,
	})
}
