package domain

import "errors"

var (
	ErrTeamEmpty = errors.New("team is empty")
	ErrNameEmpty = errors.New("name is empty")
	ErrInvalidUserID = errors.New("invalid user id")
	ErrUserAlreadyInTeam = errors.New("user already in team")
	ErrTeamIsFull = errors.New("team is full")
)