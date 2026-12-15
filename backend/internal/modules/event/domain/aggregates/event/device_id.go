package event

import (
	"errors"
	"strings"
)

var ErrInvalidDeviceID = errors.New("ErrInvalidDeviceID")

// デバイスId
type DeviceID struct {
	value string
}

func NewDeviceID(value string) (DeviceID, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return DeviceID{}, ErrInvalidDeviceID
	}

	return DeviceID{value: v}, nil
}

func (e DeviceID) Value() string {
	return e.value
}

func (e DeviceID) Equals(other DeviceID) bool {
	return e.value == other.value
}
