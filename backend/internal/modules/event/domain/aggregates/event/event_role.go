package event

import "errors"

const (
	roleOrganizer   = "organizer"    // 主催者
	roleCoOrganizer = "co_organizer" // 共同主催者
	roleStaff       = "staff"        // スタッフ
)

var (
	RoleOrganizer   = Role{value: roleOrganizer}
	RoleCoOrganizer = Role{value: roleCoOrganizer}
	RoleStaff       = Role{value: roleStaff}
)

var ErrInvalidRole = errors.New("ErrInvalidRole")

// イベントロール(主催者 / 共同主催者 / スタッフ)
type Role struct {
	value string
}

func NewRole(value string) (Role, error) {
	switch value {
	case roleOrganizer, roleCoOrganizer, roleStaff:
		return Role{value: value}, nil
	default:
		return Role{}, ErrInvalidRole
	}
}

func (e Role) Value() string {
	return e.value
}

func (e Role) Equals(other Role) bool {
	return e.value == other.value
}
