package domain

import (
	"strings"
	"time"
)

type Role string

var (
	ParticipantRole Role = "participant"
	CaptainRole     Role = "captain"
	OrganizerRole   Role = "organizer"
)

type TeamRole string

var (
	FrontendTeamRole  TeamRole = "frontend"
	BackendTeamRole   TeamRole = "backend"
	FullstackTeamRole TeamRole = "fullstack"
	DesignerTeamRole  TeamRole = "designer"
	QATeamRole        TeamRole = "qa"
	PMTeamRole        TeamRole = "pm"
)

type Profile struct {
	Name           string
	Bio            string
	TeamRole       *TeamRole
	Skills         []string
	LookingForTeam bool
}

type User struct {
	id           int64
	email        string
	passwordHash string
	role         Role
	teamID       *int64
	createdAt    time.Time
	profile      Profile
}

func NewUser(email string, passwordHash string, role Role, profile Profile) (*User, error) {
	user := User{
		email:        email,
		passwordHash: passwordHash,
		role:         role,
		createdAt:    time.Now().UTC(),
		profile:      profile,
	}

	user.email = strings.TrimSpace(user.email)
	user.profile.Name = strings.TrimSpace(user.profile.Name)
	user.profile.Bio = strings.TrimSpace(user.profile.Bio)
	if user.profile.Skills == nil {
		user.profile.Skills = []string{}
	}

	err := Validate(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func RestoreUser(id int64, email string, passwordHash string, role Role, teamID *int64, createdAt time.Time, profile Profile) (*User, error) {
	email = strings.TrimSpace(email)
	profile.Name = strings.TrimSpace(profile.Name)
	profile.Bio = strings.TrimSpace(profile.Bio)
	if profile.Skills == nil {
		profile.Skills = []string{}
	}

	err := Validate(&User{
		id:           id,
		email:        email,
		passwordHash: passwordHash,
		role:         role,
		teamID:       teamID,
		createdAt:    createdAt,
		profile:      profile,
	})
	if err != nil {
		return nil, err
	}

	return &User{
		id:           id,
		email:        email,
		passwordHash: passwordHash,
		role:         role,
		teamID:       teamID,
		createdAt:    createdAt,
		profile:      profile,
	}, nil
}

func Validate(user *User) error {
	if user.email == "" {
		return ErrInvalidEmail
	}
	if user.passwordHash == "" {
		return ErrInvalidPasswordHash
	}
	if user.role != ParticipantRole && user.role != CaptainRole && user.role != OrganizerRole {
		return ErrInvalidRole
	}
	if strings.TrimSpace(user.profile.Name) == "" {
		return ErrInvalidName
	}
	if len(user.profile.Skills) > 10 {
		return ErrTooManySkills
	}
	if user.profile.TeamRole != nil {
		switch *user.profile.TeamRole {
		case FrontendTeamRole, BackendTeamRole, FullstackTeamRole, DesignerTeamRole, QATeamRole, PMTeamRole:
		default:
			return ErrInvalidTeamRole
		}
	}
	return nil
}

func (u *User) ID() int64 {
	return u.id
}
func (u *User) Email() string {
	return u.email
}
func (u *User) Profile() Profile {
	return u.profile
}
func (u *User) PasswordHash() string {
	return u.passwordHash
}
func (u *User) Role() Role {
	return u.role
}
func (u *User) TeamID() *int64 {
	return u.teamID
}
func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

func (u *User) JoinTeam(teamID int64) error {
	if u.teamID != nil {
		return ErrUserTeamAlreadySet
	}
	u.teamID = &teamID
	u.profile.LookingForTeam = false
	return nil
}
func (u *User) LeaveTeam() {
	u.teamID = nil
	u.profile.LookingForTeam = true
}
func (u *User) ChangeRole(role Role) error {
	if role != ParticipantRole && role != CaptainRole && role != OrganizerRole {
		return ErrInvalidRole
	}
	u.role = role
	return nil
}
func (u *User) UpdateProfile(profile Profile) {
	profile.Name = strings.TrimSpace(profile.Name)
	profile.Bio = strings.TrimSpace(profile.Bio)
	if profile.Skills == nil {
		profile.Skills = []string{}
	}
	u.profile = profile
}
