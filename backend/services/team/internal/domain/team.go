package domain

type Team struct {
	id          int64
	name        string
	description string
	captainID   int64
	memberIDs   []int64
}

func NewTeam(id int64, name, description string, captainID int64, memberIDs []int64) (*Team, error) {
	team := Team{
		id:          id,
		name:        name,
		description: description,
		captainID:   captainID,
		memberIDs:   memberIDs,
	}

	if err := Validate(&team); err != nil {
		return nil, err
	}
	return &team, nil
}

func Validate(team *Team) error {
	if team == nil {
		return ErrTeamEmpty
	}
	if team.name == "" {
		return ErrNameEmpty
	}
	if len(team.description) > 500 {
		return ErrDescriptionTooLong
	}
	if team.captainID <= 0 {
		return ErrInvalidUserID
	}
	return nil
}

func (t *Team) AddMember(userID int64) error {
	if userID == 0 {
		return ErrInvalidUserID
	}
	if t.HasMember(userID) {
		return ErrUserAlreadyInTeam
	}
	if len(t.memberIDs) >= 5 {
		return ErrTeamIsFull
	}
	t.memberIDs = append(t.memberIDs, userID)
	return nil
}

func (t *Team) HasMember(userID int64) bool {
	for _, memberID := range t.memberIDs {
		if memberID == userID {
			return true
		}
	}
	return false
}

func (t *Team) ID() int64 {
	return t.id
}

func (t *Team) Name() string {
	return t.name
}

func (t *Team) Description() string {
	return t.description
}

func (t *Team) CaptainID() int64 {
	return t.captainID
}

func (t *Team) MemberIDs() []int64 {
	return append([]int64(nil), t.memberIDs...)
}
