package usecase

import "context"

func NewService(repo TeamRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateTeam(ctx context.Context, captainID int64, name, description string) (int64, error) {
	return s.repo.CreateTeam(ctx, captainID, name, description)
}

func (s *Service) GetTeam(ctx context.Context, teamID int64) (*TeamView, error) {
	return s.repo.GetTeam(ctx, teamID)
}

func (s *Service) ListTeams(ctx context.Context) ([]TeamListItem, error) {
	return s.repo.ListTeams(ctx)
}

func (s *Service) InviteToTeam(ctx context.Context, requesterID, teamID, inviteeID int64) (*InviteView, error) {
	return s.repo.InviteToTeam(ctx, requesterID, teamID, inviteeID)
}

func (s *Service) ListIncomingInvites(ctx context.Context, userID int64) ([]InviteView, error) {
	return s.repo.ListIncomingInvites(ctx, userID)
}

func (s *Service) ListOutgoingInvites(ctx context.Context, userID int64) ([]InviteView, error) {
	return s.repo.ListOutgoingInvites(ctx, userID)
}

func (s *Service) ApproveInvite(ctx context.Context, captainID, inviteID int64) (*InviteView, error) {
	return s.repo.ApproveInvite(ctx, captainID, inviteID)
}

func (s *Service) RejectInvite(ctx context.Context, captainID, inviteID int64) (*InviteView, error) {
	return s.repo.RejectInvite(ctx, captainID, inviteID)
}

func (s *Service) AcceptInvite(ctx context.Context, userID, inviteID int64) (*InviteView, error) {
	return s.repo.AcceptInvite(ctx, userID, inviteID)
}

func (s *Service) DeclineInvite(ctx context.Context, userID, inviteID int64) (*InviteView, error) {
	return s.repo.DeclineInvite(ctx, userID, inviteID)
}

func (s *Service) LeaveTeam(ctx context.Context, userID, teamID int64) error {
	return s.repo.LeaveTeam(ctx, userID, teamID)
}
