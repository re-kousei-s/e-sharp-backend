package event

import (
	"errors"
	"uuid"
)

var ErrInvalidEventID = errors.New("ErrInvalidEventID")

// イベントID
type ID struct {
	value uuid.UUID
}

func NewEventID() (ID, error) {

	return ID{value: uuid.NewV4()}, nil
}

func (e ID) Value() uuid.UUID {
	return e.value
}

func (e ID) Equals(other ID) bool {
	return e.value == other.value
}
