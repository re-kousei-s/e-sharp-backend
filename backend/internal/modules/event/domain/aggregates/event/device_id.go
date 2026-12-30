package event

import (
	"errors"
	"uuid"
)

var ErrInvalidDeviceID = errors.New("ErrInvalidDeviceID")

// デバイスId
type DeviceID struct {
	value uuid.UUID
}

func NewDeviceID() (DeviceID, error) {
	return DeviceID{value: uuid.NewV4()}, nil
}

func (e DeviceID) Value() uuid.UUID {
	return e.value
}

func (e DeviceID) Equals(other DeviceID) bool {
	return e.value == other.value
}
