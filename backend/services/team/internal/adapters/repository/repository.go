package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"
	"github.com/mikail-tommard/team-manager/services/team/internal/domain"
	"github.com/mikail-tommard/team-manager/services/team/internal/usecase"
)

const (
	roleParticipant = "participant"
	roleCaptain     = "captain"

	invitePendingCaptain = "pending_captain"
	inviteApproved       = "approved"
	inviteRejected       = "rejected_captain"
	inviteAccepted       = "accepted"
	inviteDeclined       = "declined"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateTeam(ctx context.Context, captainID int64, name, description string) (int64, error) {
	team, err := domain.NewTeam(0, name, description, captainID, []int64{captainID})
	if err != nil {
		return 0, err
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer rollback(tx)

	user, err := getUserForUpdate(ctx, tx, captainID)
	if err != nil {
		return 0, err
	}
	if user == nil {
		return 0, usecase.ErrUserNotFound
	}
	if user.TeamID != nil {
		return 0, usecase.ErrUserAlreadyHasTeam
	}

	var teamID int64
	if err := tx.QueryRowContext(
		ctx,
		`INSERT INTO teams (name, description, captain_id, created_at) VALUES ($1, $2, $3, NOW()) RETURNING id`,
		team.Name(),
		team.Description(),
		captainID,
	).Scan(&teamID); err != nil {
		return 0, err
	}

	if _, err := tx.ExecContext(
		ctx,
		`UPDATE users SET team_id = $1, role = $2, looking_for_team = false WHERE id = $3`,
		teamID,
		roleCaptain,
		captainID,
	); err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return teamID, nil
}

func (r *Repository) GetTeam(ctx context.Context, teamID int64) (*usecase.TeamView, error) {
	var team usecase.TeamView
	var createdAt time.Time
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, name, description, captain_id, created_at FROM teams WHERE id = $1`,
		teamID,
	).Scan(&team.ID, &team.Name, &team.Description, &team.CaptainID, &createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, usecase.ErrTeamNotFound
		}
		return nil, err
	}
	team.CreatedAt = createdAt.UTC().Format(time.RFC3339)

	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, name, COALESCE(team_role, ''), COALESCE(skills, '{}')
		 FROM users
		 WHERE team_id = $1
		 ORDER BY CASE WHEN id = $2 THEN 0 ELSE 1 END, name ASC`,
		teamID,
		team.CaptainID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	team.Members = make([]usecase.TeamMemberView, 0)
	for rows.Next() {
		var member usecase.TeamMemberView
		if err := rows.Scan(&member.ID, &member.Name, &member.Role, pq.Array(&member.Skills)); err != nil {
			return nil, err
		}
		team.Members = append(team.Members, member)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &team, nil
}

func (r *Repository) ListTeams(ctx context.Context) ([]usecase.TeamListItem, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT t.id, t.name, t.captain_id, captain.name, COUNT(u.id) AS member_count
		 FROM teams t
		 JOIN users captain ON captain.id = t.captain_id
		 LEFT JOIN users u ON u.team_id = t.id
		 GROUP BY t.id, captain.name
		 ORDER BY t.created_at DESC, t.id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]usecase.TeamListItem, 0)
	for rows.Next() {
		var item usecase.TeamListItem
		if err := rows.Scan(&item.ID, &item.Name, &item.CaptainID, &item.CaptainName, &item.MemberCount); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *Repository) InviteToTeam(ctx context.Context, requesterID, teamID, inviteeID int64) (*usecase.InviteView, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer rollback(tx)

	requester, err := getUserForUpdate(ctx, tx, requesterID)
	if err != nil {
		return nil, err
	}
	if requester == nil {
		return nil, usecase.ErrUserNotFound
	}
	if requester.TeamID == nil || *requester.TeamID != teamID {
		return nil, usecase.ErrForbidden
	}

	invitee, err := getUserForUpdate(ctx, tx, inviteeID)
	if err != nil {
		return nil, err
	}
	if invitee == nil {
		return nil, usecase.ErrUserNotFound
	}
	if invitee.TeamID != nil {
		return nil, usecase.ErrUserAlreadyHasTeam
	}

	memberCount, captainID, err := getTeamMetaForUpdate(ctx, tx, teamID)
	if err != nil {
		return nil, err
	}
	if captainID != requesterID {
		return nil, usecase.ErrForbidden
	}
	if memberCount >= 5 {
		return nil, domain.ErrTeamIsFull
	}

	if exists, err := hasActiveInvite(ctx, tx, teamID, inviteeID); err != nil {
		return nil, err
	} else if exists {
		return nil, usecase.ErrInviteConflict
	}

	status := inviteApproved

	var inviteID int64
	var createdAt time.Time
	if err := tx.QueryRowContext(
		ctx,
		`INSERT INTO invites (team_id, inviter_id, invitee_id, status, created_at)
		 VALUES ($1, $2, $3, $4, NOW())
		 RETURNING id, created_at`,
		teamID,
		requesterID,
		inviteeID,
		status,
	).Scan(&inviteID, &createdAt); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &usecase.InviteView{
		InviteID:  inviteID,
		TeamID:    teamID,
		InviterID: requesterID,
		InviteeID: inviteeID,
		Status:    status,
		CreatedAt: createdAt.UTC().Format(time.RFC3339),
	}, nil
}

func (r *Repository) ListIncomingInvites(ctx context.Context, userID int64) ([]usecase.InviteView, error) {
	return r.listInvites(ctx, `SELECT id, team_id, inviter_id, invitee_id, status, created_at FROM invites WHERE invitee_id = $1 ORDER BY created_at DESC`, userID)
}

func (r *Repository) ListOutgoingInvites(ctx context.Context, userID int64) ([]usecase.InviteView, error) {
	query := `
		SELECT i.id, i.team_id, i.inviter_id, i.invitee_id, i.status, i.created_at
		FROM invites i
		JOIN users u ON u.team_id = i.team_id
		WHERE u.id = $1
		ORDER BY i.created_at DESC
	`
	return r.listInvites(ctx, query, userID)
}

func (r *Repository) ApproveInvite(ctx context.Context, captainID, inviteID int64) (*usecase.InviteView, error) {
	return r.changeInviteStatusByCaptain(ctx, captainID, inviteID, inviteApproved)
}

func (r *Repository) RejectInvite(ctx context.Context, captainID, inviteID int64) (*usecase.InviteView, error) {
	return r.changeInviteStatusByCaptain(ctx, captainID, inviteID, inviteRejected)
}

func (r *Repository) AcceptInvite(ctx context.Context, userID, inviteID int64) (*usecase.InviteView, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer rollback(tx)

	invite, err := getInviteForUpdate(ctx, tx, inviteID)
	if err != nil {
		return nil, err
	}
	if invite == nil {
		return nil, usecase.ErrInviteNotFound
	}
	if invite.InviteeID != userID {
		return nil, usecase.ErrForbidden
	}
	if invite.Status != inviteApproved {
		return nil, usecase.ErrInviteInvalidState
	}

	user, err := getUserForUpdate(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, usecase.ErrUserNotFound
	}
	if user.TeamID != nil {
		return nil, usecase.ErrUserAlreadyHasTeam
	}

	memberCount, _, err := getTeamMetaForUpdate(ctx, tx, invite.TeamID)
	if err != nil {
		return nil, err
	}
	if memberCount >= 5 {
		return nil, domain.ErrTeamIsFull
	}

	if _, err := tx.ExecContext(ctx, `UPDATE invites SET status = $2 WHERE id = $1`, inviteID, inviteAccepted); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(
		ctx,
		`UPDATE invites
		 SET status = $2
		 WHERE invitee_id = $1 AND id <> $3 AND status IN ($4, $5)`,
		userID,
		inviteDeclined,
		inviteID,
		invitePendingCaptain,
		inviteApproved,
	); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET team_id = $2, looking_for_team = false WHERE id = $1`, userID, invite.TeamID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	invite.Status = inviteAccepted
	return invite, nil
}

func (r *Repository) DeclineInvite(ctx context.Context, userID, inviteID int64) (*usecase.InviteView, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer rollback(tx)

	invite, err := getInviteForUpdate(ctx, tx, inviteID)
	if err != nil {
		return nil, err
	}
	if invite == nil {
		return nil, usecase.ErrInviteNotFound
	}
	if invite.InviteeID != userID {
		return nil, usecase.ErrForbidden
	}
	if invite.Status != inviteApproved && invite.Status != invitePendingCaptain {
		return nil, usecase.ErrInviteInvalidState
	}

	if _, err := tx.ExecContext(ctx, `UPDATE invites SET status = $2 WHERE id = $1`, inviteID, inviteDeclined); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	invite.Status = inviteDeclined
	return invite, nil
}

func (r *Repository) LeaveTeam(ctx context.Context, userID, teamID int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer rollback(tx)

	user, err := getUserForUpdate(ctx, tx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return usecase.ErrUserNotFound
	}
	if user.TeamID == nil || *user.TeamID != teamID {
		return usecase.ErrForbidden
	}

	memberIDs, err := getTeamMemberIDs(ctx, tx, teamID)
	if err != nil {
		return err
	}

	var captainID int64
	err = tx.QueryRowContext(ctx, `SELECT captain_id FROM teams WHERE id = $1 FOR UPDATE`, teamID).Scan(&captainID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return usecase.ErrTeamNotFound
		}
		return err
	}

	if _, err := tx.ExecContext(ctx, `UPDATE users SET team_id = NULL, role = $2, looking_for_team = true WHERE id = $1`, userID, roleParticipant); err != nil {
		return err
	}

	if len(memberIDs) == 1 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM teams WHERE id = $1`, teamID); err != nil {
			return err
		}
		return tx.Commit()
	}

	if captainID == userID {
		nextCaptainID, err := nextCaptain(memberIDs, userID)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE teams SET captain_id = $2 WHERE id = $1`, teamID, nextCaptainID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET role = $2 WHERE id = $1`, nextCaptainID, roleCaptain); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func (r *Repository) changeInviteStatusByCaptain(ctx context.Context, captainID, inviteID int64, status string) (*usecase.InviteView, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer rollback(tx)

	invite, err := getInviteForUpdate(ctx, tx, inviteID)
	if err != nil {
		return nil, err
	}
	if invite == nil {
		return nil, usecase.ErrInviteNotFound
	}

	var actualCaptainID int64
	if err := tx.QueryRowContext(ctx, `SELECT captain_id FROM teams WHERE id = $1 FOR UPDATE`, invite.TeamID).Scan(&actualCaptainID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, usecase.ErrTeamNotFound
		}
		return nil, err
	}
	if actualCaptainID != captainID {
		return nil, usecase.ErrForbidden
	}
	if invite.Status != invitePendingCaptain {
		return nil, usecase.ErrInviteInvalidState
	}

	if _, err := tx.ExecContext(ctx, `UPDATE invites SET status = $2 WHERE id = $1`, inviteID, status); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	invite.Status = status
	return invite, nil
}

func (r *Repository) listInvites(ctx context.Context, query string, arg int64) ([]usecase.InviteView, error) {
	rows, err := r.db.QueryContext(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]usecase.InviteView, 0)
	for rows.Next() {
		invite, err := scanInvite(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *invite)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

type inviteRow struct {
	InviteID  int64
	TeamID    int64
	InviterID int64
	InviteeID int64
	Status    string
	CreatedAt string
}

type userRecord struct {
	ID     int64
	TeamID *int64
}

func getUserForUpdate(ctx context.Context, tx *sql.Tx, userID int64) (*userRecord, error) {
	var user userRecord
	err := tx.QueryRowContext(ctx, `SELECT id, team_id FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&user.ID, &user.TeamID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func getTeamMetaForUpdate(ctx context.Context, tx *sql.Tx, teamID int64) (int, int64, error) {
	var (
		memberCount int
		captainID   int64
	)

	err := tx.QueryRowContext(ctx, `SELECT captain_id FROM teams WHERE id = $1 FOR UPDATE`, teamID).Scan(&captainID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, 0, usecase.ErrTeamNotFound
		}
		return 0, 0, err
	}

	if err := tx.QueryRowContext(ctx, `SELECT COUNT(id) FROM users WHERE team_id = $1`, teamID).Scan(&memberCount); err != nil {
		return 0, 0, err
	}

	return memberCount, captainID, nil
}

func hasActiveInvite(ctx context.Context, tx *sql.Tx, teamID, inviteeID int64) (bool, error) {
	var exists bool
	err := tx.QueryRowContext(
		ctx,
		`SELECT EXISTS(
			SELECT 1 FROM invites
			WHERE team_id = $1 AND invitee_id = $2 AND status IN ($3, $4)
		)`,
		teamID,
		inviteeID,
		invitePendingCaptain,
		inviteApproved,
	).Scan(&exists)
	return exists, err
}

func getInviteForUpdate(ctx context.Context, tx *sql.Tx, inviteID int64) (*usecase.InviteView, error) {
	row := tx.QueryRowContext(ctx, `SELECT id, team_id, inviter_id, invitee_id, status, created_at FROM invites WHERE id = $1 FOR UPDATE`, inviteID)
	invite, err := scanInvite(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return invite, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanInvite(row scanner) (*usecase.InviteView, error) {
	var (
		invite    usecase.InviteView
		createdAt time.Time
	)
	if err := row.Scan(&invite.InviteID, &invite.TeamID, &invite.InviterID, &invite.InviteeID, &invite.Status, &createdAt); err != nil {
		return nil, err
	}
	invite.CreatedAt = createdAt.UTC().Format(time.RFC3339)
	return &invite, nil
}

func getTeamMemberIDs(ctx context.Context, tx *sql.Tx, teamID int64) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM users WHERE team_id = $1 ORDER BY id`, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func nextCaptain(memberIDs []int64, leavingUserID int64) (int64, error) {
	for _, id := range memberIDs {
		if id != leavingUserID {
			return id, nil
		}
	}
	return 0, fmt.Errorf("next captain not found")
}

func rollback(tx *sql.Tx) {
	_ = tx.Rollback()
}
