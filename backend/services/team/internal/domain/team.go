package domain

type Team struct {
	id int64
	name string
	captainID int64
	memberIDs []int64
}

func NewTeam(id int64, name string, captainID int64, memberIDs []int64) (*Team, error) {
	team := Team{
		id: id,
		name: name,
		captainID: captainID,
		memberIDs: memberIDs,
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