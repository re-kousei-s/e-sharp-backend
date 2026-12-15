package event

import (
	"errors"
	"strings"
)

var ErrInvalidEventID = errors.New("ErrInvalidEventID")

// イベントID
type EventID struct {
	value string
}

func NewEventID(value string) (EventID, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return EventID{}, ErrInvalidEventID
	}

	return EventID{value: v}, nil
}

func (e EventID) Value() string {
	return e.value
}

func (e EventID) Equals(other EventID) bool {
	return e.value == other.value
}
