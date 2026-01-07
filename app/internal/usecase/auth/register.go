package auth

import (
	"errors"
	"todo_api/internal/domain"
)

type RegistrationUseCase struct {
	userRepo     domain.UserRepository
	tokenRepo    domain.TokenRepository
	passwdHasher domain.PasswordHasher
	tokenService domain.TokenService
}

func NewRegistrationUseCase(usRepo domain.UserRepository, tokenRepo domain.TokenRepository, hasher domain.PasswordHasher, tokenizer domain.TokenService) *RegistrationUseCase {
	return &RegistrationUseCase{userRepo: usRepo, tokenRepo: tokenRepo, passwdHasher: hasher, tokenService: tokenizer}
}

func (r *RegistrationUseCase) Execute(email, name, strPassword, icon_path string) (string, error) {
	if !r.userRepo.CheckEmail(email) {
		return "", errors.New("email already exist")
	}

	hashedPassword := r.passwdHasher.Hash(strPassword)

	var user domain.User = domain.User{
		Name:     name,
		Email:    email,
		Password: hashedPassword,
		IconPath: icon_path,
	}

	token, err := r.tokenService.GenerateToken(user)
	if err != nil {
		return "", err
	}

	user.Token = token

	user.Id, err = r.userRepo.SaveUser(user)
	if err != nil {
		return "", err
	}

	if err = r.tokenRepo.SetTokenData(token, name, email, icon_path, user.Id); err != nil {
		return "", err
	}

	return token, nil
}
