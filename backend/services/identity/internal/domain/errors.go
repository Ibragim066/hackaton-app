package domain

import "errors"

var (
	ErrInvalidEmail        = errors.New("invalid email")
	ErrInvalidName         = errors.New("invalid name")
	ErrInvalidPasswordHash = errors.New("invalid password hash")
	ErrInvalidRole         = errors.New("invalid role")
	ErrInvalidTeamRole     = errors.New("invalid team role")
	ErrTooManySkills       = errors.New("too many skills")
	ErrUserTeamAlreadySet  = errors.New("user team already set")
)
