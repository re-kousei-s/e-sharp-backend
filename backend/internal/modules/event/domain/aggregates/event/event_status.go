package event

import "errors"

// eventの状態を表す
type Status string

const (
	// イベントが開催している状態
	EventStatusStarted Status = "started"
	// イベントが開催していない状態
	EventStatusEnded Status = "ended"
)

var ErrInvalidEventStatus = errors.New("ErrInvalidEventStatus")

// 受け取った文字列が有効な選択肢であるときだけ Status を返す
func NewEventStatus(value string) (Status, error) {
	s := Status(value)
	switch s {
	case EventStatusStarted, EventStatusEnded:
		return s, nil
	default:
		return "", ErrInvalidEventStatus
	}
}

func (e Status) Value() string {
	return string(e)
}

func (e Status) Equals(other Status) bool {
	return e == other
}
