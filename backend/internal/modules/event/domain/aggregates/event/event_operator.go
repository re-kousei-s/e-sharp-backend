package event

// イベントの操作を行うユーザーの識別子
type Operator struct {
	id   string
	role Role
}

func NewOperator(value string, role string) (Operator, error) {
	r, err := NewRole(role)
	if err != nil {
		return Operator{}, err
	}

	return Operator{id: value, role: r}, nil
}

func (e Operator) ID() string {
	return e.id
}

func (e Operator) Role() Role {
	return e.role
}
