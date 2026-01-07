package test

import (
	"testing"
	"todo_api/internal/domain"
	r "todo_api/internal/infrastructure/repository/redis"

	"github.com/redis/go-redis/v9"
)

var redisRepo = r.NewRedisRepository(redis.NewClient(&redis.Options{
	Addr:     "localhost:6379",
	Username: "go_todo_api",
	Password: "12345678",
	DB:       0,
}))

func TestSetTokenData(t *testing.T) {
	if err := redisRepo.SetTokenData("example_token", "Tony", "hello@mail.ru", "", 1); err != nil {
		t.Errorf("Have error in setting token data: %s", err)
	}
}

func TestUpdateTokenData(t *testing.T) {
	if err := redisRepo.UpdateTokenData("example_token", "James", "goodbye@dog.com", ""); err != nil {
		t.Errorf("Have error in updating token data %s", err)
	}
}

func TestGetTokenData(t *testing.T) {
	wantedData := domain.UserData{
		Name:     "James",
		Email:    "goodbye@dog.com",
		IconPath: "",
	}

	gettedData, err := redisRepo.GetTokenData("example_token")
	if err != nil {
		t.Errorf("Have error in getting token data: %s", err)
	}

	if gettedData != wantedData {
		t.Errorf("wanted %v, but getted %v", wantedData, gettedData)
	}
}

func TestDeleteToken(t *testing.T) {
	if err := redisRepo.DeleteToken("example_token"); err != nil {
		t.Errorf("Have error in deleting token: %s", err)
	}
}
