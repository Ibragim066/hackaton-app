package domain

import "time"

type Vote struct {
	id        int64
	ideaID    int64
	userID    int64
	score     int
	createdAt time.Time
	updatedAt time.Time
}

func NewVote(ideaID, userID int64, score int) (*Vote, error) {
	if score < 1 || score > 5 {
		return nil, ErrInvalidVoteScore
	}

	now := time.Now()

	return &Vote{
		ideaID:    ideaID,
		userID:    userID,
		score:     score,
		createdAt: now,
		updatedAt: now,
	}, nil
}

func RestoreVote(
	id int64,
	ideaID int64,
	userID int64,
	score int,
	createdAt time.Time,
	updatedAt time.Time,
) *Vote {
	return &Vote{
		id:        id,
		ideaID:    ideaID,
		userID:    userID,
		score:     score,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (v *Vote) ID() int64 {
	return v.id
}

func (v *Vote) IdeaID() int64 {
	return v.ideaID
}

func (v *Vote) UserID() int64 {
	return v.userID
}

func (v *Vote) Score() int {
	return v.score
}

func (v *Vote) CreatedAt() time.Time {
	return v.createdAt
}

func (v *Vote) UpdatedAt() time.Time {
	return v.updatedAt
}

func (v *Vote) UpdateScore(score int) error {
	if score < 1 || score > 5 {
		return ErrInvalidVoteScore
	}

	v.score = score
	v.updatedAt = time.Now()

	return nil
}
