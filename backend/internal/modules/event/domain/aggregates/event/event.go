package event

import "errors"

// イベント集約のドメインルール違反を表すエラー
var (
	// すでに開催中のイベントを開始しようとした
	ErrEventAlreadyStarted    = errors.New("ErrEventAlreadyStarted")
	ErrEventAlreadyEnded      = errors.New("ErrEventAlreadyEnded")      // すでに終了(未開催)のイベントを終了しようとした
	ErrOrganizerRequired      = errors.New("ErrOrganizerRequired")      // イベントに主催者が存在しない
	ErrOrganizerAlreadyExists = errors.New("ErrOrganizerAlreadyExists") // 主催者を追加しようとした(主催者は1イベントにつき1人のみ)
	ErrOperatorAlreadyExists  = errors.New("ErrOperatorAlreadyExists")  // すでに運営者として登録されているユーザーを追加しようとした
	ErrOperatorNotFound       = errors.New("ErrOperatorNotFound")       // 指定した運営者がイベントに存在しない
	ErrCannotRemoveOrganizer  = errors.New("ErrCannotRemoveOrganizer")  // 主催者を運営者から削除しようとした
	ErrFloorNameAlreadyExists = errors.New("ErrFloorNameAlreadyExists") // イベント内に同じ名前のフロアがすでに存在する
	ErrFloorNotFound          = errors.New("ErrFloorNotFound")          // 指定したフロアがイベントに存在しない
	ErrDeviceAlreadyAttached  = errors.New("ErrDeviceAlreadyAttached")  // フロアにすでに端末が紐づいている
	ErrDeviceNotAttached      = errors.New("ErrDeviceNotAttached")      // フロアに端末が紐づいていない
	ErrDeviceUsedOnOtherFloor = errors.New("ErrDeviceUsedOnOtherFloor") // 端末がイベント内の別のフロアにすでに紐づいている
)

// イベント集約
type Event struct {
	id        ID
	name      Name
	status    Status
	operators []Operator
	floors    []*Floor
}

// 新しいイベントを作成する。
// 作成者は主催者(organizer)として登録され、イベントは未開催(ended)状態で始まる。
func New(name Name, organizerID string) (*Event, error) {
	id, err := NewEventID()
	if err != nil {
		return nil, err
	}

	organizer, err := NewOperator(organizerID, RoleOrganizer.Value())
	if err != nil {
		return nil, err
	}

	return &Event{
		id:        id,
		name:      name,
		status:    EventStatusEnded,
		operators: []Operator{organizer},
		floors:    []*Floor{},
	}, nil
}

// 永続化から取得した値でイベントを再構築する。
func Reconstruct(id ID, name Name, status Status, operators []Operator, floors []*Floor) *Event {
	return &Event{
		id:        id,
		name:      name,
		status:    status,
		operators: append([]Operator(nil), operators...),
		floors:    append([]*Floor(nil), floors...),
	}
}

// イベントを開催状態にする
func (e *Event) Start() error {
	if e.status.Equals(EventStatusStarted) {
		return ErrEventAlreadyStarted
	}
	e.status = EventStatusStarted
	return nil
}

// イベントを終了状態にする
func (e *Event) End() error {
	if e.status.Equals(EventStatusEnded) {
		return ErrEventAlreadyEnded
	}
	e.status = EventStatusEnded
	return nil
}

// イベント名を変更する
func (e *Event) Rename(name Name) {
	e.name = name
}

// イベント運営者(共同主催者 / スタッフ)を追加する。
// 主催者は1イベントにつき1人のみ。
func (e *Event) AddOperator(operator Operator) error {
	if operator.Role().Equals(RoleOrganizer) {
		return ErrOrganizerAlreadyExists
	}
	if _, ok := e.findOperatorIndex(operator.ID()); ok {
		return ErrOperatorAlreadyExists
	}
	e.operators = append(e.operators, operator)
	return nil
}

// イベント運営者を削除する。主催者は削除できない。
func (e *Event) RemoveOperator(operatorID string) error {
	i, ok := e.findOperatorIndex(operatorID)
	if !ok {
		return ErrOperatorNotFound
	}
	if e.operators[i].Role().Equals(RoleOrganizer) {
		return ErrCannotRemoveOrganizer
	}
	e.operators = append(e.operators[:i], e.operators[i+1:]...)
	return nil
}

// イベント内にフロアを作成する。フロア名はイベント内で一意。
func (e *Event) CreateFloor(name FloorName) (*Floor, error) {
	for _, f := range e.floors {
		if f.Name().Equals(name) {
			return &Floor{}, ErrFloorNameAlreadyExists
		}
	}

	floor, err := NewFloor(name)
	if err != nil {
		return &Floor{}, err
	}
	e.floors = append(e.floors, floor)
	return floor, nil
}

// イベント内のフロアを削除する
func (e *Event) RemoveFloor(floorID FloorID) error {
	for i, f := range e.floors {
		if f.ID().Equals(floorID) {
			e.floors = append(e.floors[:i], e.floors[i+1:]...)
			return nil
		}
	}
	return ErrFloorNotFound
}

// フロアに端末を紐づける。1つの端末は、イベント内で1つのフロアにのみ紐づけられる。
func (e *Event) AttachDevice(floorID FloorID, deviceID DeviceID) error {
	floor, err := e.findFloor(floorID)
	if err != nil {
		return err
	}
	for _, f := range e.floors {
		if f == floor {
			continue
		}
		if d, ok := f.DeviceID(); ok && d.Equals(deviceID) {
			return ErrDeviceUsedOnOtherFloor
		}
	}
	return floor.attachDevice(deviceID)
}

// フロアの端末の紐づけを解除する。
func (e *Event) DetachDevice(floorID FloorID) error {
	floor, err := e.findFloor(floorID)
	if err != nil {
		return err
	}
	return floor.detachDevice()
}

// イベント内の全フロアの端末の紐づけを解除する。イベント終了時に使う。
func (e *Event) DetachAllDevices() {
	for _, f := range e.floors {
		f.deviceID = nil
	}
}

func (e *Event) findFloor(floorID FloorID) (*Floor, error) {
	for _, f := range e.floors {
		if f.ID().Equals(floorID) {
			return f, nil
		}
	}
	return nil, ErrFloorNotFound
}

// 指定ユーザーがイベントの運営者かどうかを返す
func (e *Event) CanOperate(operatorID string) bool {
	_, ok := e.findOperatorIndex(operatorID)
	return ok
}

// イベントの主催者を返す
func (e *Event) Organizer() (Operator, error) {
	for _, o := range e.operators {
		if o.Role().Equals(RoleOrganizer) {
			return o, nil
		}
	}
	return Operator{}, ErrOrganizerRequired
}

func (e *Event) findOperatorIndex(operatorID string) (int, bool) {
	for i, o := range e.operators {
		if o.ID() == operatorID {
			return i, true
		}
	}
	return 0, false
}

// ゲッター

func (e *Event) ID() ID {
	return e.id
}

func (e *Event) Name() Name {
	return e.name
}

func (e *Event) Status() Status {
	return e.status
}

func (e *Event) Operators() []Operator {
	return append([]Operator(nil), e.operators...)
}

func (e *Event) Floors() []*Floor {
	return append([]*Floor(nil), e.floors...)
}
