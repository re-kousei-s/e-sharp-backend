package event

// イベント集約内のエンティティ。生成・変更はEvent経由で行う。
type Floor struct {
	id       FloorID
	name     FloorName
	deviceID *DeviceID
}

// 新しいフロアを作成する。
func NewFloor(name FloorName) (*Floor, error) {
	id, err := NewFloorID()
	if err != nil {
		return &Floor{}, err
	}
	return &Floor{id: id, name: name}, nil
}

// 永続化層から取得した値でフロアを再構築する
func ReconstituteFloor(id FloorID, name FloorName, deviceID *DeviceID) *Floor {
	return &Floor{id: id, name: name, deviceID: deviceID}
}

func (f *Floor) ID() FloorID {
	return f.id
}

func (f *Floor) Name() FloorName {
	return f.name
}

// 紐づけられている端末IDを返す。未紐づけの場合は第2戻り値がfalseになる。
func (f *Floor) DeviceID() (DeviceID, bool) {
	if f.deviceID == nil {
		return DeviceID{}, false
	}
	return *f.deviceID, true
}

// 端末を紐づける。すでに紐づいている場合はエラー。
// イベント内での端末の重複チェックはEvent側で行う。
func (f *Floor) attachDevice(deviceID DeviceID) error {
	if f.deviceID != nil {
		return ErrDeviceAlreadyAttached
	}
	f.deviceID = &deviceID
	return nil
}

// 端末の紐づけを解除する。紐づいていない場合はエラー。
func (f *Floor) detachDevice() error {
	if f.deviceID == nil {
		return ErrDeviceNotAttached
	}
	f.deviceID = nil
	return nil
}
