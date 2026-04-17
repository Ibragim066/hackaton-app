package usecase

import (
	"context"

	"github.com/mikail-tommard/team-manager/services/idea/internal/domain"
)

type Service struct {
	ideas IdeaRepository
	votes VoteRepository
	users UserRepository
}

func NewService(ideas IdeaRepository, votes VoteRepository, users UserRepository) *Service {
	return &Service{
		ideas: ideas,
		votes: votes,
		users: users,
	}
}

func (s *Service) CreateIdea(ctx context.Context, userID int64, title, description string) (*domain.Idea, error) {
	idea, err := domain.NewIdea(title, description, userID)
	if err != nil {
		return nil, err
	}

	if err := s.ideas.Create(ctx, idea); err != nil {
		return nil, err
	}

	return idea, nil
}

func (s *Service) UpdateIdea(ctx context.Context, userID, ideaID int64, title, description string) (*domain.Idea, error) {
	idea, err := s.ideas.ByID(ctx, ideaID)
	if err != nil {
		return nil, err
	}
	if idea == nil {
		return nil, domain.ErrIdeaNotFound
	}

	if err := idea.UpdateContent(userID, title, description); err != nil {
		return nil, err
	}

	if err := s.ideas.Update(ctx, idea); err != nil {
		return nil, err
	}

	return idea, nil
}

func (s *Service) ChangeIdeaStatus(ctx context.Context, userID, ideaID int64, next domain.IdeaStatus) (*domain.Idea, error) {
	idea, err := s.ideas.ByID(ctx, ideaID)
	if err != nil {
		return nil, err
	}
	if idea == nil {
		return nil, domain.ErrIdeaNotFound
	}

	user, err := s.users.ByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, domain.ErrForbiddenIdeaStatusChange
	}

	if !canChangeIdeaStatus(user, idea, next) {
		return nil, domain.ErrForbiddenIdeaStatusChange
	}

	if err := idea.ChangeStatus(next); err != nil {
		return nil, err
	}

	if err := s.ideas.Update(ctx, idea); err != nil {
		return nil, err
	}

	return idea, nil
}

func (s *Service) ListIdeas(ctx context.Context, status *domain.IdeaStatus) ([]*domain.Idea, error) {
	return s.ideas.List(ctx, status)
}

func (s *Service) ListIdeaRatings(ctx context.Context, status *domain.IdeaStatus) ([]IdeaRating, error) {
	return s.ideas.ListRatings(ctx, status)
}

func (s *Service) Vote(ctx context.Context, userID, ideaID int64, score int) (float64, int, error) {
	idea, err := s.ideas.ByID(ctx, ideaID)
	if err != nil {
		return 0, 0, err
	}
	if idea == nil {
		return 0, 0, domain.ErrIdeaNotFound
	}

	if idea.Status() != domain.StatusVoting {
		return 0, 0, domain.ErrIdeaNotVoting
	}
	if idea.AuthorID() == userID {
		return 0, 0, domain.ErrSelfVoteForbidden
	}

	vote, err := s.votes.ByIdeaAndUser(ctx, ideaID, userID)
	if err != nil {
		return 0, 0, err
	}

	if vote == nil {
		vote, err = domain.NewVote(ideaID, userID, score)
		if err != nil {
			return 0, 0, err
		}
	} else {
		if err := vote.UpdateScore(score); err != nil {
			return 0, 0, err
		}
	}

	if err := s.votes.Upsert(ctx, vote); err != nil {
		return 0, 0, err
	}

	return s.votes.StatsByIdea(ctx, ideaID)
}

func (s *Service) TopIdeas(ctx context.Context, limit int) ([]IdeaRating, error) {
	return s.ideas.Top(ctx, limit)
}

func canChangeIdeaStatus(user *User, idea *domain.Idea, next domain.IdeaStatus) bool {
	isOrganizer := user.Role == "organizer"
	isAuthor := user.ID == idea.AuthorID()

	switch idea.Status() {
	case domain.StatusDraft:
		return next == domain.StatusVoting && (isAuthor || isOrganizer)
	case domain.StatusVoting:
		return isOrganizer && (next == domain.StatusApproved || next == domain.StatusDraft)
	case domain.StatusApproved:
		return isOrganizer && next == domain.StatusInProgress
	default:
		return false
	}
}
