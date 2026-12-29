package event

import (
	"errors"
	"strings"
	"testing"
)

func mustName(t *testing.T, v string) Name {
	t.Helper()
	n, err := NewName(v)
	if err != nil {
		t.Fatalf("NewName(%q): %v", v, err)
	}
	return n
}

func mustFloorName(t *testing.T, v string) FloorName {
	t.Helper()
	n, err := NewFloorName(v)
	if err != nil {
		t.Fatalf("NewFloorName(%q): %v", v, err)
	}
	return n
}

func mustDeviceID(t *testing.T) DeviceID {
	t.Helper()
	d, err := NewDeviceID()
	if err != nil {
		t.Fatalf("NewDeviceID: %v", err)
	}
	return d
}

func mustOperator(t *testing.T, id, role string) Operator {
	t.Helper()
	o, err := NewOperator(id, role)
	if err != nil {
		t.Fatalf("NewOperator(%q, %q): %v", id, role, err)
	}
	return o
}

func newEvent(t *testing.T) *Event {
	t.Helper()
	e, err := New(mustName(t, "テストイベント"), "organizer-1")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return e
}

func TestNew(t *testing.T) {
	e := newEvent(t)

	if !e.Status().Equals(EventStatusEnded) {
		t.Errorf("初期状態は ended のはず: %v", e.Status())
	}
	org, err := e.Organizer()
	if err != nil {
		t.Fatalf("Organizer: %v", err)
	}
	if org.ID() != "organizer-1" {
		t.Errorf("主催者ID = %q", org.ID())
	}
	if len(e.Floors()) != 0 {
		t.Errorf("初期フロアは空のはず")
	}
}

func TestNewNameAndFloorName(t *testing.T) {
	long := strings.Repeat("あ", 65)
	ok := strings.Repeat("あ", 64)

	for _, v := range []string{"", "   ", long} {
		if _, err := NewName(v); !errors.Is(err, ErrInvalidName) {
			t.Errorf("NewName(%q) err = %v", v, err)
		}
		if _, err := NewFloorName(v); !errors.Is(err, ErrInvalidFloorName) {
			t.Errorf("NewFloorName(%q) err = %v", v, err)
		}
	}
	if _, err := NewName(ok); err != nil {
		t.Errorf("64文字は有効のはず: %v", err)
	}
	if n, _ := NewName("  foo  "); n.Value() != "foo" {
		t.Errorf("前後の空白はトリムされるはず: %q", n.Value())
	}
}

func TestNewRoleAndStatus(t *testing.T) {
	if _, err := NewRole("unknown"); !errors.Is(err, ErrInvalidRole) {
		t.Errorf("err = %v", err)
	}
	if _, err := NewEventStatus("unknown"); !errors.Is(err, ErrInvalidEventStatus) {
		t.Errorf("err = %v", err)
	}
	if _, err := NewOperator("u", "unknown"); !errors.Is(err, ErrInvalidRole) {
		t.Errorf("err = %v", err)
	}
}

func TestStartEnd(t *testing.T) {
	e := newEvent(t)

	if err := e.End(); !errors.Is(err, ErrEventAlreadyEnded) {
		t.Errorf("未開催でEnd: err = %v", err)
	}
	if err := e.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !e.Status().Equals(EventStatusStarted) {
		t.Errorf("status = %v", e.Status())
	}
	if err := e.Start(); !errors.Is(err, ErrEventAlreadyStarted) {
		t.Errorf("開催中にStart: err = %v", err)
	}
	if err := e.End(); err != nil {
		t.Errorf("End: %v", err)
	}
}

func TestRename(t *testing.T) {
	e := newEvent(t)
	e.Rename(mustName(t, "新しい名前"))
	if e.Name().Value() != "新しい名前" {
		t.Errorf("name = %q", e.Name().Value())
	}
}

func TestOperators(t *testing.T) {
	e := newEvent(t)

	if err := e.AddOperator(mustOperator(t, "org-2", "organizer")); !errors.Is(err, ErrOrganizerAlreadyExists) {
		t.Errorf("主催者の追加: err = %v", err)
	}
	if err := e.AddOperator(mustOperator(t, "staff-1", "staff")); err != nil {
		t.Fatalf("AddOperator: %v", err)
	}
	if err := e.AddOperator(mustOperator(t, "staff-1", "co_organizer")); !errors.Is(err, ErrOperatorAlreadyExists) {
		t.Errorf("重複追加: err = %v", err)
	}
	if !e.CanOperate("staff-1") || e.CanOperate("nobody") {
		t.Errorf("CanOperate が期待と異なる")
	}

	if err := e.RemoveOperator("organizer-1"); !errors.Is(err, ErrCannotRemoveOrganizer) {
		t.Errorf("主催者の削除: err = %v", err)
	}
	if err := e.RemoveOperator("nobody"); !errors.Is(err, ErrOperatorNotFound) {
		t.Errorf("存在しない運営者の削除: err = %v", err)
	}
	if err := e.RemoveOperator("staff-1"); err != nil {
		t.Errorf("RemoveOperator: %v", err)
	}
	if e.CanOperate("staff-1") {
		t.Errorf("削除後は運営できないはず")
	}
}

func TestOperatorsReturnsCopy(t *testing.T) {
	e := newEvent(t)
	ops := e.Operators()
	ops[0] = mustOperator(t, "hacker", "staff")
	if !e.CanOperate("organizer-1") || e.CanOperate("hacker") {
		t.Errorf("ゲッターの戻り値の変更が集約に影響している")
	}
}

func TestOrganizerRequired(t *testing.T) {
	e := Reconstruct(ID{}, mustName(t, "x"), EventStatusEnded, nil, nil)
	if _, err := e.Organizer(); !errors.Is(err, ErrOrganizerRequired) {
		t.Errorf("err = %v", err)
	}
}

func TestFloors(t *testing.T) {
	e := newEvent(t)

	f, err := e.CreateFloor(mustFloorName(t, "1F"))
	if err != nil {
		t.Fatalf("CreateFloor: %v", err)
	}
	if _, err := e.CreateFloor(mustFloorName(t, "1F")); !errors.Is(err, ErrFloorNameAlreadyExists) {
		t.Errorf("重複フロア名: err = %v", err)
	}
	if len(e.Floors()) != 1 {
		t.Fatalf("floors = %d", len(e.Floors()))
	}

	if err := e.RemoveFloor(f.ID()); err != nil {
		t.Errorf("RemoveFloor: %v", err)
	}
	if err := e.RemoveFloor(f.ID()); !errors.Is(err, ErrFloorNotFound) {
		t.Errorf("削除済みフロアの削除: err = %v", err)
	}
}

func TestDevices(t *testing.T) {
	e := newEvent(t)
	f1, _ := e.CreateFloor(mustFloorName(t, "1F"))
	f2, _ := e.CreateFloor(mustFloorName(t, "2F"))
	d1 := mustDeviceID(t)
	d2 := mustDeviceID(t)

	if _, ok := f1.DeviceID(); ok {
		t.Errorf("初期状態は未紐づけのはず")
	}
	if err := e.DetachDevice(f1.ID()); !errors.Is(err, ErrDeviceNotAttached) {
		t.Errorf("未紐づけの解除: err = %v", err)
	}

	if err := e.AttachDevice(f1.ID(), d1); err != nil {
		t.Fatalf("AttachDevice: %v", err)
	}
	if got, ok := f1.DeviceID(); !ok || !got.Equals(d1) {
		t.Errorf("紐づいた端末が一致しない")
	}
	if err := e.AttachDevice(f1.ID(), d2); !errors.Is(err, ErrDeviceAlreadyAttached) {
		t.Errorf("別端末での二重紐づけ: err = %v", err)
	}
	if err := e.AttachDevice(f1.ID(), d1); !errors.Is(err, ErrDeviceAlreadyAttached) {
		t.Errorf("同じ端末の再紐づけ: err = %v", err)
	}
	if err := e.AttachDevice(f2.ID(), d1); !errors.Is(err, ErrDeviceUsedOnOtherFloor) {
		t.Errorf("別フロアで使用中の端末: err = %v", err)
	}
	if err := e.AttachDevice(FloorID{}, d2); !errors.Is(err, ErrFloorNotFound) {
		t.Errorf("存在しないフロア: err = %v", err)
	}

	if err := e.DetachDevice(f1.ID()); err != nil {
		t.Errorf("DetachDevice: %v", err)
	}
	if err := e.AttachDevice(f2.ID(), d1); err != nil {
		t.Errorf("解除後は別フロアに紐づけ可能なはず: %v", err)
	}
}

func TestDetachAllDevices(t *testing.T) {
	e := newEvent(t)
	f1, _ := e.CreateFloor(mustFloorName(t, "1F"))
	f2, _ := e.CreateFloor(mustFloorName(t, "2F"))
	_ = e.AttachDevice(f1.ID(), mustDeviceID(t))
	_ = e.AttachDevice(f2.ID(), mustDeviceID(t))

	e.DetachAllDevices()

	for _, f := range e.Floors() {
		if _, ok := f.DeviceID(); ok {
			t.Errorf("フロア %s の端末が解除されていない", f.Name().Value())
		}
	}
}

func TestReconstituteFloor(t *testing.T) {
	id, _ := NewFloorID()
	d := mustDeviceID(t)

	f := ReconstituteFloor(id, mustFloorName(t, "1F"), &d)
	if got, ok := f.DeviceID(); !ok || !got.Equals(d) {
		t.Errorf("端末が復元されていない")
	}
	if _, ok := ReconstituteFloor(id, mustFloorName(t, "1F"), nil).DeviceID(); ok {
		t.Errorf("nilなら未紐づけのはず")
	}
}
