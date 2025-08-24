package repository

import (
	"gorm.io/gorm"
)

type IUserRepository interface {
	//isi daftar functionnya
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) IUserRepository {
	return &userRepository{db: db}
}
