package domain

import "errors"

var (
	ErrInvalidEmail        = errors.New("invalid email")
	ErrInvalidPasswordHash = errors.New("invalid password hash")
	ErrInvalidRole         = errors.New("invalid role")
	ErrUserTeamAlreadySet  = errors.New("user team already set")
)
