package auth

import "todo_api/internal/domain"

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
