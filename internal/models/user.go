package models

type User struct {
	Base
	Email         string `gorm:"uniqueIndex;required" validate:"required,email"`
	FirstName     string `gorm:"required" validate:"required,min=3,max=64"`
	LastName      string `gorm:"required" validate:"required,min=3,max=64"`
	PasswordHash  string `json:"-"`
	EmailVerified bool

	Memberships []ProjectMember `gorm:"foreignKey:userID;references:ID"`
}
