package server

import (
	"testing"

	"github.com/xujintao/balgass/src/server-connect/service/model"
)

type testActioner struct{}

func (testActioner) ServerAction(string, any) {}

func TestRegistrationUpdatesAndUnregisters(t *testing.T) {
	var manager serverManager
	manager.init()
	manager.RegisterActioner(testActioner{})
	manager.Register(&model.MsgRegister{
		ServerState: model.ServerState{Code: 1, Percent: 10},
		Config:      model.ServerConfig{Code: 1, Host: "127.0.0.1", Port: 56900, Visible: false, Name: "Old"},
	})
	if got := manager.GetServerList(); len(got) != 0 {
		t.Fatalf("hidden server listed: %+v", got)
	}
	manager.Register(&model.MsgRegister{
		ServerState: model.ServerState{Code: 1, Percent: 20},
		Config:      model.ServerConfig{Code: 1, Host: "127.0.0.2", Port: 56901, Visible: true, Name: "New"},
	})
	if got := manager.GetServer(1); got == nil || got.Host != "127.0.0.2" || got.Port != 56901 || got.Name != "New" {
		t.Fatalf("registration did not refresh config: %+v", got)
	}
	if got := manager.GetServerList(); len(got) != 1 || got[0].Percent != 20 {
		t.Fatalf("registration did not refresh list: %+v", got)
	}
	manager.Unregister(&model.MsgUnregister{Code: 1})
	if manager.GetServer(1) != nil || len(manager.GetServerList()) != 0 {
		t.Fatal("unregistered server is still available")
	}
}

func TestVisibleServerQueries(t *testing.T) {
	var manager serverManager
	manager.init()
	manager.RegisterActioner(testActioner{})

	if list := manager.GetServerList(); list == nil || len(list) != 0 {
		t.Fatalf("empty list should be non-nil empty slice, got %#v", list)
	}

	manager.Register(&model.MsgRegister{
		ServerState: model.ServerState{Code: 2, Name: "NonPVP", Percent: 35, Type_: 1},
		Config:      model.ServerConfig{Code: 2, Host: "127.0.0.2", Port: 56902, Visible: true, Name: "NonPVP"},
	})
	manager.Register(&model.MsgRegister{
		ServerState: model.ServerState{Code: 0, Name: "Regular", Percent: 10, Type_: 0},
		Config:      model.ServerConfig{Code: 0, Host: "127.0.0.1", Port: 56900, Visible: true, Name: "Regular"},
	})
	manager.Register(&model.MsgRegister{
		ServerState: model.ServerState{Code: 1, Name: "Hidden", Percent: 50, Type_: 0},
		Config:      model.ServerConfig{Code: 1, Host: "127.0.0.3", Port: 56901, Visible: false, Name: "Hidden"},
	})

	list := manager.GetServerList()
	if len(list) != 2 {
		t.Fatalf("len(list) = %d, want 2: %+v", len(list), list)
	}
	if *list[0] != (model.ServerState{Code: 0, Name: "Regular", Percent: 10, Type_: 0}) {
		t.Fatalf("unexpected first item: %+v", *list[0])
	}
	if *list[1] != (model.ServerState{Code: 2, Name: "NonPVP", Percent: 35, Type_: 1}) {
		t.Fatalf("unexpected second item: %+v", *list[1])
	}
	if got := manager.GetServer(0); got == nil || got.Host != "127.0.0.1" || got.Port != 56900 || got.Name != "Regular" || !got.Visible {
		t.Fatalf("unexpected server 0: %+v", got)
	}
	if got := manager.GetServer(99); got != nil {
		t.Fatalf("missing server should not be returned: %+v", got)
	}
}
