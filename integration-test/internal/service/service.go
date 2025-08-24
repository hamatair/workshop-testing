package service

import "ws-testing/integration-test/internal/repository"

type Service struct {
	UserService IUserService
}

func NewService(repo *repository.Repository) *Service {
	return &Service{
		UserService: NewUserService(repo.UserRepository),
	}
}
