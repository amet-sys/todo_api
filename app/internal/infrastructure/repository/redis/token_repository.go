package redis

import (
	"context"
	"encoding/json"
	"todo_api/internal/domain"

	"github.com/redis/go-redis/v9"
)

type RedisRepository struct {
	db *redis.Client

	domain.TokenRepository
}

func NewRedisRepository(rdb *redis.Client) *RedisRepository {
	return &RedisRepository{
		db: rdb,
	}
}

func (r *RedisRepository) SetTokenData(token, name, email, iconPath string, userId int) error {
	data := domain.UserData{
		Name:     name,
		Email:    email,
		IconPath: iconPath,
		UserId:   userId,
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return r.db.Set(context.TODO(), token, bytes, 0).Err()
}

func (r *RedisRepository) UpdateTokenData(token, name, email, iconPath string) error {
	val, err := r.db.Get(context.TODO(), token).Result()
	if err != nil {
		return err
	}

	var data domain.UserData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return err
	}

	if name != "" {
		data.Name = name
	}
	if email != "" {
		data.Email = email
	}
	if iconPath != "" {
		data.IconPath = iconPath
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return r.db.Set(context.TODO(), token, bytes, 0).Err()
}

func (r *RedisRepository) DeleteToken(token string) error {
	return r.db.Del(context.TODO(), token).Err()
}

func (r *RedisRepository) GetTokenData(token string) (domain.UserData, error) {
	val, err := r.db.Get(context.TODO(), token).Result()
	if err != nil {
		return domain.UserData{}, err
	}

	var data domain.UserData
	err = json.Unmarshal([]byte(val), &data)
	return data, err
}
