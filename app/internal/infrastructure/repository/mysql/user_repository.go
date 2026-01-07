package mysql

import (
	"database/sql"
	"log"
	"todo_api/internal/domain"
)

type MySqlRepository struct {
	db *sql.DB

	domain.UserRepository
}

func NewMySqlRepository(db *sql.DB) *MySqlRepository {
	return &MySqlRepository{db: db}
}

func (r *MySqlRepository) SaveUser(user domain.User) (int, error) {
	result, err := r.db.Exec("insert into Users (email, name, password, icon_path, token) values (?, ?, ?, ?, ?)", user.Email, user.Name, user.Password, user.IconPath, user.Token)
	if err != nil {
		return -1, err
	}

	if num, err := result.LastInsertId(); err != nil {
		return -1, err
	} else {
		return int(num), nil
	}
}

func (r *MySqlRepository) UpdateUser(user domain.User) error {
	_, err := r.db.Exec("update Users set name = ?, password = ?, icon_path = ?, token = ? where email = ?", user.Name, user.Password, user.IconPath, user.Token, user.Email)
	if err != nil {
		return err
	}

	return nil
}

func (r *MySqlRepository) CheckEmail(email string) bool {
	var count int

	err := r.db.QueryRow("select count(email) from Users where email = ?", email).Scan(&count)
	if err != nil {
		log.Printf("Ошибка проверки электронной почты: %s", err)
		return false
	} else if count > 0 {
		return false
	}

	return true
}

func (r *MySqlRepository) GetUser(email string) (domain.User, error) {
	var user domain.User = domain.User{Email: email}

	err := r.db.QueryRow("select id, name, password, icon_path, token from Users where email = ?", email).Scan(&user.Id, &user.Name, &user.Password, &user.IconPath, &user.Token)
	if err != nil {
		return domain.User{}, err
	}

	return user, nil
}

func (r *MySqlRepository) DeleteUser(email string) error {
	_, err := r.db.Exec("delete from Users where email = ?", email)
	if err != nil {
		return err
	}

	return nil
}
