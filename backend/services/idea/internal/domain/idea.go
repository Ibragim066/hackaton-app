package domain

import (
	"strings"
	"time"
)

type IdeaStatus string

const (
	StatusDraft      IdeaStatus = "draft"
	StatusVoting     IdeaStatus = "voting"
	StatusApproved   IdeaStatus = "approved"
	StatusInProgress IdeaStatus = "in_progress"
)

type Idea struct {
	id          int64
	title       string
	description string
	authorID    int64
	status      IdeaStatus
	createdAt   time.Time
	updatedAt   time.Time
}

func NewIdea(title, description string, authorID int64) (*Idea, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)

	if title == "" {
		return nil, ErrIdeaTitleRequired
	}
	if description == "" {
		return nil, ErrIdeaDescriptionRequired
	}

	now := time.Now()

	return &Idea{
		title:       title,
		description: description,
		authorID:    authorID,
		status:      StatusDraft,
		createdAt:   now,
		updatedAt:   now,
	}, nil
}

func RestoreIdea(
	id int64,
	title string,
	description string,
	authorID int64,
	status IdeaStatus,
	createdAt time.Time,
	updatedAt time.Time,
) *Idea {
	return &Idea{
		id:          id,
		title:       title,
		description: description,
		authorID:    authorID,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
	}
}

func (i *Idea) ID() int64 {
	return i.id
}

func (i *Idea) Title() string {
	return i.title
}

func (i *Idea) Description() string {
	return i.description
}

func (i *Idea) AuthorID() int64 {
	return i.authorID
}

func (i *Idea) Status() IdeaStatus {
	return i.status
}

func (i *Idea) CreatedAt() time.Time {
	return i.createdAt
}

func (i *Idea) UpdatedAt() time.Time {
	return i.updatedAt
}

func (i *Idea) UpdateContent(userID int64, title, description string) error {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)

	if i.authorID != userID {
		return ErrForbiddenIdeaEdit
	}
	if i.status != StatusDraft {
		return ErrIdeaNotDraft
	}
	if title == "" {
		return ErrIdeaTitleRequired
	}
	if description == "" {
		return ErrIdeaDescriptionRequired
	}

	i.title = title
	i.description = description
	i.updatedAt = time.Now()

	return nil
}

func (i *Idea) ChangeStatus(next IdeaStatus) error {
	if !i.status.CanTransitionTo(next) {
		return ErrInvalidIdeaStatusTransition
	}

	i.status = next
	i.updatedAt = time.Now()

	return nil
}

func (s IdeaStatus) CanTransitionTo(next IdeaStatus) bool {
	switch s {
	case StatusDraft:
		return next == StatusVoting
	case StatusVoting:
		return next == StatusApproved || next == StatusDraft
	case StatusApproved:
		return next == StatusInProgress
	default:
		return false
	}
}

func (i *Idea) SetID(id int64) {
	i.id = id
}
