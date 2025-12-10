package services

import (
	"mymongoapp/models"
	"mymongoapp/repository"
)

type UserService struct {
	Repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{
		Repo: repo,
	}
}

func (s *UserService) CreateUser(user *models.User) error {
	return s.Repo.CreateUser(user)
}
func (s *UserService) GetUserStats() ([]*models.UserStats, error) {
	return s.Repo.GetUserStats()
}
func (s *UserService) GetUserSpending() ([]*models.UserSpending, error) {
	return s.Repo.GetUserSpends()
}
