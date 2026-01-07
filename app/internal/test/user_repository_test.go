package test

import (
	"testing"
	"todo_api/internal/domain"
	"todo_api/internal/infrastructure/database"
	mysql "todo_api/internal/infrastructure/repository/mysql"
)

var repo = mysql.NewMySqlRepository(database.ConnectMySQLDB("todo_api:12345678@tcp(localhost:3306)/todo_api_db"))

func TestSaveUser(t *testing.T) {
	user := domain.User{Email: "Vasya@gmail.com", Name: "Vasya", Password: "1234567", IconPath: "xxxx"}

	_, get := repo.SaveUser(user)

	if get != nil {
		t.Errorf("wanted nil, but getted %v", get)
		return
	}
}

func TestUpdateUser(t *testing.T) {
	user := domain.User{Email: "Vasya@gmail.com", Name: "Petya", Password: "1234567", IconPath: "xxxx"}

	get := repo.UpdateUser(user)

	if get != nil {
		t.Errorf("wanted nil, but getted %v", get)
		return
	}
}

func TestCheckEmail(t *testing.T) {
	email := "Petya@gmail.com"

	want := true
	get := repo.CheckEmail(email)

	if get != want {
		t.Errorf("wanted %v, but getted %v", want, get)
		return
	}
}

func TestGetUser(t *testing.T) {
	email := "Vasya@gmail.com"

	var want, get struct {
		user domain.User
		err  error
	}

	want.user = domain.User{Email: "Vasya@gmail.com", Name: "Petya", Password: "1234567", IconPath: "xxxx"}
	want.err = nil
	get.user, get.err = repo.GetUser(email)

	want.user.Id = get.user.Id

	if get != want {
		t.Errorf("wanted %v, but getted %v", want, get)
		return
	}
}

func TestDeleteUser(t *testing.T) {
	email := "Vasya@gmail.com"

	get := repo.DeleteUser(email)

	if get != nil {
		t.Errorf("wanted nil, but getted %v", get)
		return
	}
}
