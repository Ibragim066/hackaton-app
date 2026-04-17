package usecase

import "errors"

var (
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrInvalidCredential = errors.New("invalid credential")
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidRefresh    = errors.New("invalid refresh token")
)
