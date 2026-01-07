package database

import (
	"context"
	"database/sql"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

func ConnectMySQLDB(url string) *sql.DB {
	db, err := sql.Open("mysql", url)
	if err != nil {
		panic(err)
	}

	go func() {
		defer db.Close()

		for {
			if err := db.Ping(); err != nil {
				log.Fatalf("Сбой MySQL базы данных: %s", err)
				return
			}

			time.Sleep(1 * time.Minute)
		}
	}()

	if !CreateMySQLTables(db) {
		log.Println("Сбой при попытке создания таблиц")
	}

	return db
}

func CreateMySQLTables(db *sql.DB) bool {
	usersDBCreation := `
		CREATE TABLE IF NOT EXISTS Users(
			id INT AUTO_INCREMENT PRIMARY KEY,
			email VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			password VARCHAR(255) NOT NULL,
			icon_path TEXT,
			token TEXT
		);
	`

	tasksDBCreation := `
		CREATE TABLE IF NOT EXISTS Tasks(
			id INT AUTO_INCREMENT PRIMARY KEY,
			user_id INT NOT NULL,
			name VARCHAR(255) NOT NULL,
			description TEXT,
			flag INT NOT NULL
		)
	`

	if _, err := db.Exec(usersDBCreation); err != nil {
		log.Printf("Таблица Users не была создана: %s", err)

		return false
	}

	if _, err := db.Exec(tasksDBCreation); err != nil {
		log.Printf("Таблица Tasks не была создана: %s", err)

		return false
	}

	return true
}

func ConnectRedisDB(redis_url, redis_user, redis_user_password string) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     redis_url,
		Username: redis_user,
		Password: redis_user_password,
		DB:       0,
	})

	go func(){
		for{
			if status:= rdb.Ping(context.TODO()); status.Err() != nil{
				log.Fatalf("Соединение с RedisDB потеряно: %s", status.Err())
			}

			time.Sleep(1 * time.Minute)
		}
		
	}()

	return rdb
}