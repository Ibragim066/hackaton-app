package usecase

import "context"

type TeamRepository interface {
	CreateTeam(ctx context.Context, captainID int64, name, description string) (int64, error)
	GetTeam(ctx context.Context, teamID int64) (*TeamView, error)
	ListTeams(ctx context.Context) ([]TeamListItem, error)
	InviteToTeam(ctx context.Context, requesterID, teamID, inviteeID int64) (*InviteView, error)
	ListIncomingInvites(ctx context.Context, userID int64) ([]InviteView, error)
	ListOutgoingInvites(ctx context.Context, userID int64) ([]InviteView, error)
	ApproveInvite(ctx context.Context, captainID, inviteID int64) (*InviteView, error)
	RejectInvite(ctx context.Context, captainID, inviteID int64) (*InviteView, error)
	AcceptInvite(ctx context.Context, userID, inviteID int64) (*InviteView, error)
	DeclineInvite(ctx context.Context, userID, inviteID int64) (*InviteView, error)
	LeaveTeam(ctx context.Context, userID, teamID int64) error
}

type Service struct {
	repo TeamRepository
}

type TeamView struct {
	ID          int64
	Name        string
	Description string
	CaptainID   int64
	Members     []TeamMemberView
	CreatedAt   string
}

type TeamMemberView struct {
	ID     int64
	Name   string
	Role   string
	Skills []string
}

type TeamListItem struct {
	ID          int64
	Name        string
	MemberCount int
	CaptainID   int64
	CaptainName string
}

type InviteView struct {
	InviteID  int64
	TeamID    int64
	InviterID int64
	InviteeID int64
	Status    string
	CreatedAt string
}
