package models

import "gorm.io/gorm"

type Role struct {
	gorm.Model
	Name        string `gorm:"unique;not null" json:"name"`
	Description string `json:"description"`
}

type User struct {
	gorm.Model
	Username string `gorm:"unique;not null" json:"username"`
	Password string `gorm:"not null" json:"-"` 
	Email    string `gorm:"unique;not null" json:"email"`
	RoleID   uint   `json:"role_id"`
	Role     Role   `json:"role"`
}