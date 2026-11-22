package repositories

import "errors"

var (
	ErrDuplicateUser = errors.New("user already exists")
	ErrInvalidOrderBy	= errors.New("invalid order option")
	ErrInvalidOrderDir = errors.New("invalid order direction")
)