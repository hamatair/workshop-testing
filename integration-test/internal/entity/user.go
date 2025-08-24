package entity

import "github.com/google/uuid"

type User struct {
	ID    uuid.UUID `json:"id" gorm:"type:varchar(36);primary_key;"`
	Name  string    `json:"name" gorm:"type:varchar(255);not null;"`
	Email string    `json:"email" gorm:"type:varchar(255);not null;unique"`
}
