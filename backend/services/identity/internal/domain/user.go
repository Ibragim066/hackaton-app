package domain

import "strings"

type Role string

var (
	ParticipantRole Role = "participant"
	CaptainRole     Role = "captain"
	OrganizerRole   Role = "organizer"
)

type Profile struct {
	Name   string
	Bio    string
	Skills []string
}

type User struct {
	id           int64
	email        string
	passwordHash string
	role         Role
	teamID       *int64
	profile      Profile
}

func NewUser(email string, passwordHash string, role Role, profile Profile) (*User, error) {
	user := User{
		email:        email,
		passwordHash: passwordHash,
		role:         role,
		profile:      profile,
	}

	user.email = strings.TrimSpace(user.email)

	err := Validate(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func RestoreUser(id int64, email string, passwordHash string, role Role, teamID *int64, profile Profile) (*User, error) {
	email = strings.TrimSpace(email)

	err := Validate(&User{
		id:           id,
		email:        email,
		passwordHash: passwordHash,
		role:         role,
		teamID:       teamID,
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

func (u *User) JoinTeam(teamID int64) error {
	if u.teamID != nil {
		return ErrUserTeamAlreadySet
	}
	u.teamID = &teamID
	return nil
}
func (u *User) LeaveTeam() {
	u.teamID = nil
}
func (u *User) ChangeRole(role Role) error {
	if role != ParticipantRole && role != CaptainRole && role != OrganizerRole {
		return ErrInvalidRole
	}
	u.role = role
	return nil
}
func (u *User) UpdateProfile(profile Profile) {
	u.profile = profile
}
