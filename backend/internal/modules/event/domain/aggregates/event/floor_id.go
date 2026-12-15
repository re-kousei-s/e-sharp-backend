package event

import (
	"errors"
	"strings"
)

type FloorID struct {
	value string
}

var ErrInvalidFloorID = errors.New("ErrInvalidFloorID")

func NewFloorID(value string) (FloorID, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return FloorID{}, ErrInvalidFloorID
	}

	return FloorID{value: v}, nil
}

func (e FloorID) Value() string {
	return e.value
}

func (e FloorID) Equals(other FloorID) bool {
	return e.value == other.value
}
