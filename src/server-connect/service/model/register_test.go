package model

import (
	"encoding/binary"
	"testing"
)

func registration(code uint16, host, name, rawURL string, port uint16, visible byte) []byte {
	buf := []byte{0, 0, 0, 35, 1}
	binary.LittleEndian.PutUint16(buf[1:3], code)
	var paddedHost [16]byte
	copy(paddedHost[:], host)
	buf = append(buf, paddedHost[:]...)
	buf = binary.LittleEndian.AppendUint16(buf, port)
	buf = append(buf, visible, byte(len(name)))
	buf = append(buf, name...)
	buf = append(buf, byte(len(rawURL)))
	return append(buf, rawURL...)
}

func TestRegisterUnmarshal(t *testing.T) {
	var msg MsgRegister
	if err := msg.Unmarshal(registration(12, "127.0.0.1", "Market", "http://localhost:8081", 56912, 0)); err != nil {
		t.Fatal(err)
	}
	if msg.Code != 12 || msg.Config.Code != 12 || msg.Config.Host != "127.0.0.1" || msg.Config.Port != 56912 || msg.Config.Visible || msg.Config.Name != "Market" || msg.Config.URL != "http://localhost:8081" || msg.Percent != 35 || msg.Type_ != 1 {
		t.Fatalf("unexpected registration: %+v", msg)
	}
	if err := msg.Unmarshal(registration(12, "game.r2f2.com", "Market", "https://game.r2f2.com/s1", 56912, 0)); err != nil || msg.Config.Host != "game.r2f2.com" || msg.Config.URL != "https://game.r2f2.com/s1" {
		t.Fatalf("domain registration = %+v, %v", msg, err)
	}
	reply, err := (&MsgGetServerReply{Server: msg.Config}).Marshal()
	if err != nil || string(reply[:len(msg.Config.Host)]) != msg.Config.Host || reply[len(msg.Config.Host)] != 0 {
		t.Fatalf("domain reply = %v, %v", reply, err)
	}
}

func TestRegisterUnmarshalRejectsInvalid(t *testing.T) {
	valid := registration(1, "127.0.0.1", "Regular", "http://localhost:8081", 56900, 1)
	for _, change := range []func([]byte) []byte{
		func(b []byte) []byte { return b[:24] },
		func(b []byte) []byte { return b[:25+len("Regular")] },
		func(b []byte) []byte { return b[:len(b)-1] },
		func(b []byte) []byte { b[21], b[22] = 0, 0; return b },
		func(b []byte) []byte { b[23] = 2; return b },
		func(b []byte) []byte { b[5] = 0; return b },
		func(b []byte) []byte { b[5] = ':'; return b },
		func(b []byte) []byte { return registration(1, "127.0.0.1", "Regular", "ws://localhost:8081/api/game", 56900, 1) },
	} {
		buf := append([]byte(nil), valid...)
		if err := new(MsgRegister).Unmarshal(change(buf)); err == nil {
			t.Fatal("accepted invalid registration")
		}
	}
}
