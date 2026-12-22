package model

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"github.com/xujintao/balgass/src/server-game/game/item"
)

func TestViewportItemNewDropProtocol(t *testing.T) {
	it := item.NewItem(0, 0)
	itemData, err := it.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		newDrop bool
		high    byte
	}{
		{name: "new drop", newDrop: true, high: 0x80},
		{name: "existing item", newDrop: false, high: 0x00},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := &CreateViewportItem{Index: 5, X: 11, Y: 22, Item: it, NewDrop: tc.newDrop}
			reply := &MsgCreateViewportItemReply{Items: []*CreateViewportItem{entry}}
			want := append([]byte{1, tc.high, 5, 11, 22}, itemData...)
			// Encoding must preserve the entry for every recipient.
			for i := 0; i < 2; i++ {
				got, err := reply.Marshal()
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, want) {
					t.Fatalf("packet = %x, want %x", got, want)
				}
				if entry.Index != 5 || entry.NewDrop != tc.newDrop {
					t.Fatalf("encoding modified viewport entry: %+v", entry)
				}
			}
		})
	}
}

func TestViewportPlayerRideItemProtocol(t *testing.T) {
	for _, rideItem := range []int{item.Code(13, 3), -1} {
		reply := MsgCreateViewportPlayerReply{
			Players: []*CreateViewportPlayer{{MuunRideItem: rideItem}},
		}
		data, err := reply.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if got := int(binary.BigEndian.Uint16(data[41:43])); got != rideItem&0xFFFF {
			t.Fatalf("ride item = %d, want %d", got, rideItem&0xFFFF)
		}
	}
}

func TestViewportPlayerFullSetProtocol(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fullSet bool
		wantBit byte
	}{
		{name: "without full set", fullSet: false, wantBit: 0x00},
		{name: "with full set", fullSet: true, wantBit: 0x01},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply := MsgCreateViewportPlayerReply{
				Players: []*CreateViewportPlayer{{FullSet: tc.fullSet}},
			}
			data, err := reply.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			// count(1) + index(2) + x(1) + y(1) + chars[11] => offset 16
			if got := data[16] & 0x01; got != tc.wantBit {
				t.Fatalf("chars[11] & 0x01 = %#x, want %#x", got, tc.wantBit)
			}
		})
	}
}

func TestMasterSkillRepliesMarshalFloatBits(t *testing.T) {
	reply := MsgLearnMasterSkillReply{
		MsgMasterSkill: MsgMasterSkill{
			MasterSkillCurValue:  1.5,
			MasterSkillNextValue: 2.25,
		},
	}
	data, err := reply.Marshal()
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if got := binary.LittleEndian.Uint32(data[16:20]); got != math.Float32bits(1.5) {
		t.Fatalf("cur value bits = %#x, want %#x", got, math.Float32bits(1.5))
	}
	if got := binary.LittleEndian.Uint32(data[20:24]); got != math.Float32bits(2.25) {
		t.Fatalf("next value bits = %#x, want %#x", got, math.Float32bits(2.25))
	}

	list := MsgMasterSkillListReply{
		Skills: []*MsgMasterSkill{{
			MasterSkillCurValue:  1.5,
			MasterSkillNextValue: 2.25,
		}},
	}
	data, err = list.Marshal()
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if got := binary.LittleEndian.Uint32(data[11:15]); got != math.Float32bits(1.5) {
		t.Fatalf("list cur value bits = %#x, want %#x", got, math.Float32bits(1.5))
	}
	if got := binary.LittleEndian.Uint32(data[15:19]); got != math.Float32bits(2.25) {
		t.Fatalf("list next value bits = %#x, want %#x", got, math.Float32bits(2.25))
	}
}

func TestUseSkillDurationProtocol(t *testing.T) {
	var duration MsgUseSkillDuration
	if err := duration.Unmarshal([]byte{
		11, 0x01, 22, 0x02, 3, 0x04, 5, 0x06, 7, 8,
	}); err != nil {
		t.Fatalf("duration Unmarshal() error = %v", err)
	}
	if duration.X != 11 || duration.Y != 22 || duration.Dir != 3 ||
		duration.Skill != 0x0102 || duration.Target != 0x0406 ||
		duration.Dis != 5 || duration.TargetPos != 7 || duration.MagicKey != 8 {
		t.Fatalf("duration = %#v", duration)
	}

	reply, err := (&MsgUseSkillDurationReply{
		X: 11, Y: 22, Dir: 3, Skill: 0x0102, Index: 0x0406,
	}).Marshal()
	if err != nil {
		t.Fatalf("duration reply Marshal() error = %v", err)
	}
	if want := []byte{11, 22, 3, 0x01, 0x04, 0x02, 0x06}; !bytes.Equal(reply, want) {
		t.Fatalf("duration reply = %v, want %v", reply, want)
	}

	buf := []byte{0x01, 6, 0x02, 11, 12, 13}
	for i := 0; i < 6; i++ {
		buf = append(buf, byte(i), byte(i+1), byte(i+10))
	}
	var multi MsgUseSkillAttackMultiTarget
	if err := multi.Unmarshal(buf); err != nil {
		t.Fatalf("multi target Unmarshal() error = %v", err)
	}
	if multi.Skill != 0x0102 || multi.X != 11 || multi.Serial != 12 || multi.Y != 13 {
		t.Fatalf("multi target = %#v", multi)
	}
	if len(multi.Targets) != 5 {
		t.Fatalf("target count = %d, want 5", len(multi.Targets))
	}
	if got := multi.Targets[0]; got.Target != 10 || got.MagicKey != 1 {
		t.Fatalf("first target = %#v", got)
	}
	if err := multi.Unmarshal(buf[:len(buf)-1]); err == nil {
		t.Fatal("truncated multi target packet was accepted")
	}
}

func TestTeleportProtocolIncludesSkillDestination(t *testing.T) {
	var msg MsgTeleport
	if err := msg.Unmarshal([]byte{0, 0, 0, 123, 45}); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if msg.GateNumber != 0 || msg.X != 123 || msg.Y != 45 {
		t.Fatalf("teleport = %#v", msg)
	}
	if err := msg.Unmarshal([]byte{0, 0, 0, 123}); err == nil {
		t.Fatal("truncated teleport packet was accepted")
	}
}

func TestNovaCountProtocol(t *testing.T) {
	data, err := (&MsgNovaCountReply{
		Index: 0x1234,
		Type:  40,
		Count: 7,
	}).Marshal()
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if want := []byte{0x12, 0x34, 40, 0, 7}; !bytes.Equal(data, want) {
		t.Fatalf("nova count = %v, want %v", data, want)
	}
}

func TestEffectInfoProtocol(t *testing.T) {
	data, err := (&MsgEffectInfoReply{
		Index: 0x1234,
		Type:  0x10,
	}).Marshal()
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if want := []byte{0x12, 0x34, 0x10}; !bytes.Equal(data, want) {
		t.Fatalf("effect info = %v, want %v", data, want)
	}
}
