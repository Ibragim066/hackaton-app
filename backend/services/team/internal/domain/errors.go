package domain

import "errors"

var (
	ErrTeamEmpty          = errors.New("team is empty")
	ErrNameEmpty          = errors.New("name is empty")
	ErrDescriptionTooLong = errors.New("description is too long")
	ErrInvalidUserID      = errors.New("invalid user id")
	ErrInvalidTeamID      = errors.New("invalid team id")
	ErrUserAlreadyInTeam  = errors.New("user already in team")
	ErrTeamIsFull         = errors.New("team is full")
)
