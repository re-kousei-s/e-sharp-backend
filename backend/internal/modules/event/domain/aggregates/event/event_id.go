package event

import (
	"errors"
	"strings"
)

var ErrInvalidEventID = errors.New("ErrInvalidEventID")

// イベントID
type ID struct {
	value string
}

func NewEventID(value string) (ID, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return ID{}, ErrInvalidEventID
	}

	return ID{value: v}, nil
}

func (e ID) Value() string {
	return e.value
}

func (e ID) Equals(other ID) bool {
	return e.value == other.value
}
