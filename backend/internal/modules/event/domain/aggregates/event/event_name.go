package event

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// イベント名の最大文字数
const nameMaxLength = 64

var ErrInvalidName = errors.New("ErrInvalidName")

// イベント名
type Name struct {
	value string
}

func NewName(value string) (Name, error) {
	v := strings.TrimSpace(value)
	if v == "" || utf8.RuneCountInString(v) > nameMaxLength {
		return Name{}, ErrInvalidName
	}

	return Name{value: v}, nil
}

func (e Name) Value() string {
	return e.value
}

func (e Name) Equals(other Name) bool {
	return e.value == other.value
}
