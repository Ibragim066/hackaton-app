package domain

import "errors"

var (
	ErrIdeaNotFound                = errors.New("idea not found")
	ErrIdeaTitleRequired           = errors.New("idea title is required")
	ErrIdeaDescriptionRequired     = errors.New("idea description is required")
	ErrIdeaNotDraft                = errors.New("idea is not in draft status")
	ErrForbiddenIdeaEdit           = errors.New("forbidden to edit this idea")
	ErrForbiddenIdeaStatusChange   = errors.New("forbidden to change this idea status")
	ErrInvalidVoteScore            = errors.New("vote score must be between 1 and 5")
	ErrIdeaNotVoting               = errors.New("idea is not in voting status")
	ErrSelfVoteForbidden           = errors.New("you cannot vote for your own idea")
	ErrInvalidIdeaStatusTransition = errors.New("invalid idea status transition")
)
