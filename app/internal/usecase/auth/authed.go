package auth

import (
	"errors"
	"todo_api/internal/domain"
)

type AuthenticatedUseCase struct {
	tokenRepo domain.TokenRepository
	userRepo  domain.UserRepository
}

func NewAuthedUseCase(tokenRepo domain.TokenRepository, userRepo domain.UserRepository) *AuthenticatedUseCase {
	return &AuthenticatedUseCase{
		tokenRepo: tokenRepo,
		userRepo:  userRepo,
	}
}

func (a *AuthenticatedUseCase) GetDataFromToken(token string) (domain.UserData, error) {
	userData, err := a.tokenRepo.GetTokenData(token)
	if err != nil {
		return domain.UserData{}, err
	}

	return userData, nil
}

func (a *AuthenticatedUseCase) RemoveToken(token string) error {
	if err := a.tokenRepo.DeleteToken(token); err != nil {
		return err
	}

	return nil
}

func (a *AuthenticatedUseCase) UpdateUser(email, name, iconpath *string) error {
	if email == nil {
		return errors.New("empty email")
	}

	user, err := a.userRepo.GetUser(*email)
	if err != nil {
		return err
	}

	if name != nil {
		user.Name = *name
	}

	if iconpath != nil {
		user.IconPath = *iconpath
	}

	if err = a.userRepo.UpdateUser(user); err != nil {
		return err
	}

	if err = a.tokenRepo.UpdateTokenData(user.Token, user.Name, user.Email, user.IconPath); err != nil {
		return err
	}

	return nil
}
