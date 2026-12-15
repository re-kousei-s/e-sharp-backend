package event

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// フロア名の最大文字数
const floorNameMaxLength = 64

var ErrInvalidFloorName = errors.New("ErrInvalidFloorName")

type FloorName struct {
	value string
}

func NewFloorName(value string) (FloorName, error) {
	v := strings.TrimSpace(value)
	if v == "" || utf8.RuneCountInString(v) > floorNameMaxLength {
		return FloorName{}, ErrInvalidFloorName
	}

	return FloorName{value: v}, nil
}

func (e FloorName) Value() string {
	return e.value
}

func (e FloorName) Equals(other FloorName) bool {
	return e.value == other.value
}
