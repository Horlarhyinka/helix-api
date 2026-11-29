package services

import "errors"

var (
	ErrUserAlreadyExists        = errors.New("user already exists")
	ErrPasswordMismatch         = errors.New("password mismatched")
	ErrEmailAndPasswordRequired = errors.New("email and password and required")
	ErrUserNotFound             = errors.New("user not found")
)
