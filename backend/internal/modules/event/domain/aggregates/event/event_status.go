package event

import "errors"

// eventの状態を表す
type EventStatus string

const (
	// イベントが開催している状態
	EventStatusStarted EventStatus = "started"
	// イベントが開催していない状態
	EventStatusEnded EventStatus = "ended"
)

var ErrInvalidEventStatus = errors.New("ErrInvalidEventStatus")

// 受け取った文字列が有効な選択肢であるときだけ EventStatus を返す
func NewEventStatus(value string) (EventStatus, error) {
	s := EventStatus(value)
	switch s {
	case EventStatusStarted, EventStatusEnded:
		return s, nil
	default:
		return "", ErrInvalidEventStatus
	}
}

func (e EventStatus) Value() string {
	return string(e)
}

func (e EventStatus) Equals(other EventStatus) bool {
	return e == other
}
