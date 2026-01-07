package auth

import (
	"errors"
	"strings"
	"todo_api/internal/domain"
)

type LoginUseCase struct {
	userRepo     domain.UserRepository
	tokenRepo    domain.TokenRepository
	passwdHasher domain.PasswordHasher
	tokenService domain.TokenService
}

func NewLoginUseCase(userRepo domain.UserRepository, tokenRepo domain.TokenRepository, hasher domain.PasswordHasher, tokenizer domain.TokenService) *LoginUseCase {
	return &LoginUseCase{
		userRepo:     userRepo,
		tokenRepo:    tokenRepo,
		passwdHasher: hasher,
		tokenService: tokenizer,
	}
}

func (uc *LoginUseCase) Execute(email, password string) (string, error) {
	userData, err := uc.userRepo.GetUser(email)
	if err != nil {
		return "", err
	}

	plainPassword := uc.passwdHasher.Hash(password)

	if !uc.passwdHasher.Verify(plainPassword, userData.Password) {
		return "", errors.New("not veryfied")
	}

	_, err = uc.tokenService.ValidateToken(userData.Token)

	if err == nil {
		if err = uc.tokenRepo.SetTokenData(userData.Token, userData.Name, userData.Email, userData.IconPath, userData.Id); err != nil {
			return "", err
		}

		return userData.Token, nil
	} else if strings.Contains(err.Error(), "expired") {
		if err = uc.tokenRepo.DeleteToken(userData.Token); err != nil {
			return "", err
		}

		token, _ := uc.tokenService.GenerateToken(userData)

		userData.Token = token
		if err := uc.userRepo.UpdateUser(userData); err != nil {
			return "", err
		}

		if err = uc.tokenRepo.SetTokenData(token, userData.Name, userData.Email, userData.IconPath, userData.Id); err != nil {
			return "", err
		}

		return token, nil
	}

	return "", err
}
