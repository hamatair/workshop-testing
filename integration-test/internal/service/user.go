package service

import (
	"ws-testing/integration-test/internal/repository"
)

type IUserService interface {
	//isi daftar functionnya
	
}

type userService struct {
	repo repository.IUserRepository
}

func NewUserService(r repository.IUserRepository) IUserService {
	return &userService{repo: r}
}
