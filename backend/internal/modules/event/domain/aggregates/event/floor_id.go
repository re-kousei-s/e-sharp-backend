package event

import (
	"errors"
	"uuid"
)

type FloorID struct {
	value uuid.UUID
}

var ErrInvalidFloorID = errors.New("ErrInvalidFloorID")

func NewFloorID() (FloorID, error) {
	return FloorID{value: uuid.NewV4()}, nil
}

func (e FloorID) Value() uuid.UUID {
	return e.value
}

func (e FloorID) Equals(other FloorID) bool {
	return e.value == other.value
}
