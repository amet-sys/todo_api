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

	if err = runMigrations(db); err != nil {
		log.Fatalf("Migrations failed: %s", err)
		return nil
	}

	return db
}

func ConnectRedisDB(redis_url, redis_user, redis_user_password string) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     redis_url,
		Username: redis_user,
		Password: redis_user_password,
		DB:       0,
	})

	go func() {
		for {
			if status := rdb.Ping(context.TODO()); status.Err() != nil {
				log.Fatalf("Соединение с RedisDB потеряно: %s", status.Err())
			}

			time.Sleep(1 * time.Minute)
		}
	}()

	return rdb
}
