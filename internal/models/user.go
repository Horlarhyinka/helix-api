package models


type User struct {
	Base
	Email        string `gorm:"uniqueIndex;required" validate:"required,email"`
	PasswordHash string `json:"-"`

	Memberships	 []ProjectMember `gorm:"foreignKey:userID;references:ID"`
}
