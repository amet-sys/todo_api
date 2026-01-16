package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func runMigrations(db *sql.DB) error {
	// Создаем драйвер для MySQL
	driver, err := mysql.WithInstance(db, &mysql.Config{
		MigrationsTable: "schema_migrations", // таблица для хранения версий миграций
	})
	if err != nil {
		return fmt.Errorf("failed to create MySQL driver: %w", err)
	}

	// Создаем мигратор
	// Важно: путь должен быть абсолютным или относительным от места запуска
	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations", // путь к папке с миграциями
		"mysql",
		driver,
	)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}

	// Выполняем все pending миграции вверх
	err = m.Up()
	if err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations up: %w", err)
	}

	if err == migrate.ErrNoChange {
		log.Println("No new migrations to apply")
	} else {
		log.Println("All migrations applied successfully")
	}

	// Получаем текущую версию для информации
	version, dirty, err := m.Version()
	if err != nil && err != migrate.ErrNilVersion {
		return fmt.Errorf("failed to get migration version: %w", err)
	}

	if err == migrate.ErrNilVersion {
		log.Println("No migrations have been applied yet")
	} else {
		log.Printf("Current database version: %d (dirty: %v)", version, dirty)
	}

	return nil
}
