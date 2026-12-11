package model

import (
	"encoding/binary"
	"testing"
)

func TestServerRegisterMarshal(t *testing.T) {
	msg := MsgServerRegister{Code: 12, Percent: 35, Type_: 1, Host: "127.0.0.1", Port: 56912, Visible: true, Name: "Market", URL: "http://localhost:8081"}
	data, err := msg.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	nameEnd := 25 + len(msg.Name)
	if len(data) != nameEnd+1+len(msg.URL) || binary.LittleEndian.Uint16(data[1:3]) != 12 ||
		string(data[5:14]) != msg.Host || binary.LittleEndian.Uint16(data[21:23]) != 56912 ||
		data[23] != 1 || data[24] != byte(len(msg.Name)) || string(data[25:nameEnd]) != msg.Name ||
		data[nameEnd] != byte(len(msg.URL)) || string(data[nameEnd+1:]) != msg.URL {
		t.Fatalf("unexpected registration bytes: %v", data)
	}
	msg.Host = "game.r2f2.com"
	msg.URL = "https://game.r2f2.com/s1"
	data, err = msg.Marshal()
	if err != nil || string(data[5:len(msg.Host)+5]) != msg.Host || data[5+len(msg.Host)] != 0 || string(data[nameEnd+1:]) != msg.URL {
		t.Fatalf("domain registration = %v, %v", data, err)
	}
	msg.Host = "::1"
	if _, err := msg.Marshal(); err == nil {
		t.Fatal("accepted non-IPv4 address")
	}
	msg.Host = "127.0.0.1"
	msg.URL = "ws://localhost:8081/api/game"
	if _, err := msg.Marshal(); err == nil {
		t.Fatal("accepted non-HTTP URL")
	}
}
