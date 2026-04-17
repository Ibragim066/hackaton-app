package usecase

import "errors"

var (
	ErrTeamNotFound       = errors.New("team not found")
	ErrInviteNotFound     = errors.New("invite not found")
	ErrForbidden          = errors.New("forbidden")
	ErrInviteConflict     = errors.New("invite already exists")
	ErrInviteInvalidState = errors.New("invite has invalid state")
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyHasTeam = errors.New("user already has team")
)
