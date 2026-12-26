package handle

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/xujintao/balgass/src/server-game/game"
	"github.com/xujintao/balgass/src/server-game/game/model"
)

type testMapWSConn struct {
	t      *testing.T
	cancel context.CancelFunc
}

func (c *testMapWSConn) Addr() string {
	return "testMapWSConn"
}

func (c *testMapWSConn) Write(msg any) error {
	reply, err := WSHandle.marshal(msg)
	if err != nil {
		c.t.Errorf("WSHandle.marshal failed [err]%v\n", err)
		return err
	}
	if reply["action"] == "SubscribeMapReply" {
		c.cancel()
	}
	return nil
}

func (c *testMapWSConn) Close() error {
	return nil
}

type testPlayerWSConn struct {
	t      *testing.T
	events chan map[string]any
}

func (c *testPlayerWSConn) Addr() string {
	return "testPlayerWSConn"
}

func (c *testPlayerWSConn) Write(msg any) error {
	reply, err := WSHandle.marshal(msg)
	if err != nil {
		c.t.Errorf("WSHandle.marshal failed [err]%v\n", err)
		return err
	}
	raw, err := json.Marshal(reply)
	if err != nil {
		c.t.Errorf("json.Marshal failed [err]%v\n", err)
		return err
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		c.t.Errorf("json.Unmarshal failed [err]%v\n", err)
		return err
	}
	c.events <- decoded
	return nil
}

func (c *testPlayerWSConn) Close() error {
	return nil
}

func waitWSEvent(t *testing.T, events <-chan map[string]any, wantAction string) map[string]any {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case evt := <-events:
			if evt["action"] == wantAction {
				return evt
			}
		case <-deadline:
			t.Fatalf("timed out waiting for websocket action %q", wantAction)
		}
	}
}

func TestWSMarshalJSONFields(t *testing.T) {
	cases := []struct {
		name     string
		msg      any
		action   string
		wantKeys []string
	}{
		{
			name:     "ConnectReply",
			msg:      &model.MsgConnectReply{Result: 1, ID: 100, Version: "1.04.44"},
			action:   "ConnectReply",
			wantKeys: []string{"result", "id", "version"},
		},
		{
			name:     "LoginReply",
			msg:      &model.MsgLoginReply{Result: 1},
			action:   "LoginReply",
			wantKeys: []string{"result"},
		},
		{
			name:     "EnableCharacterClassReply",
			msg:      &model.MsgEnableCharacterClassReply{Class: 0xFF},
			action:   "EnableCharacterClassReply",
			wantKeys: []string{"class"},
		},
		{
			name:     "ResetCharacterReply",
			msg:      &model.MsgResetCharacterReply{Reset: "012345678901234567"},
			action:   "ResetCharacterReply",
			wantKeys: []string{"reset"},
		},
		{
			name: "GetCharacterListReply",
			msg: &model.MsgGetCharacterListReply{
				EnableCharacterClass: 0xFF,
				WarehouseExpansion:   1,
				CharacterList: []*model.MsgCharacter{
					{Index: 0, Name: "Hero", Level: 10, Class: 1},
				},
			},
			action:   "GetCharacterListReply",
			wantKeys: []string{"enable_character_class", "move_cnt", "count", "warehouse_expansion", "character_list"},
		},
		{
			name: "LoadCharacterReply",
			msg: &model.MsgLoadCharacterReply{
				X: 125, Y: 125, MapNumber: 0, Dir: 1,
				Experience: 100, NextExperience: 1000,
				Strength: 28, Dexterity: 20, Vitality: 25, Energy: 10,
				Money: 5000,
			},
			action:   "LoadCharacterReply",
			wantKeys: []string{"x", "y", "map_number", "dir", "experience", "next_experience", "strength", "money"},
		},
		{
			name:     "HPReply",
			msg:      &model.MsgHPReply{Position: -2, HP: 110, SD: 50},
			action:   "HPReply",
			wantKeys: []string{"position", "hp", "flag", "sd"},
		},
		{
			name:     "MPReply",
			msg:      &model.MsgMPReply{Position: -1, MP: 40, AG: 20},
			action:   "MPReply",
			wantKeys: []string{"position", "mp", "ag"},
		},
		{
			name:     "MoveReply",
			msg:      &model.MsgMoveReply{Number: 1001, X: 130, Y: 128, Dir: 3},
			action:   "MoveReply",
			wantKeys: []string{"number", "x", "y", "dir"},
		},
		{
			name: "CreateViewportPlayerReply",
			msg: &model.MsgCreateViewportPlayerReply{
				Players: []*model.CreateViewportPlayer{
					{Index: 1001, Name: "Hero", X: 125, Y: 125, Class: 1, Level: 10},
				},
			},
			action:   "CreateViewportPlayerReply",
			wantKeys: []string{"players"},
		},
		{
			name: "CreateViewportMonsterReply",
			msg: &model.MsgCreateViewportMonsterReply{
				Monsters: []*model.CreateViewportMonster{
					{Index: 10, Class: 249, X: 130, Y: 120, Level: 1},
				},
			},
			action:   "CreateViewportMonsterReply",
			wantKeys: []string{"monsters"},
		},
		{
			name:     "ActionReply",
			msg:      &model.MsgActionReply{Index: 1001, Dir: 3, Action: 122, Target: 0},
			action:   "ActionReply",
			wantKeys: []string{"index", "dir", "action", "target"},
		},
		{
			name:     "LogoutReply",
			msg:      &model.MsgLogoutReply{Flag: 1},
			action:   "LogoutReply",
			wantKeys: []string{"flag"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reply, err := WSHandle.marshal(tc.msg)
			if err != nil {
				t.Fatal(err)
			}
			if reply["action"] != tc.action {
				t.Fatalf("action = %v, want %q", reply["action"], tc.action)
			}
			raw, err := json.Marshal(reply["out"])
			if err != nil {
				t.Fatal(err)
			}
			var out map[string]any
			if err := json.Unmarshal(raw, &out); err != nil {
				t.Fatal(err)
			}
			for _, k := range tc.wantKeys {
				if _, ok := out[k]; !ok {
					t.Fatalf("missing key %q in %s", k, string(raw))
				}
			}
		})
	}
}

func TestWSActionInputRegistration(t *testing.T) {
	if _, ok := WSHandle.wsIns["Action"]; !ok {
		t.Fatal("Action is not registered in WSHandle.wsIns")
	}
	var msg model.MsgAction
	if err := json.Unmarshal([]byte(`{"dir":3,"action":122}`), &msg); err != nil {
		t.Fatalf("unmarshal MsgAction: %v", err)
	}
	if msg.Dir != 3 || msg.Action != 122 {
		t.Fatalf("MsgAction = %+v, want {Dir:3 Action:122}", msg)
	}
}

func TestWSHandle(t *testing.T) {
	game.Game.Start()
	defer game.Game.Close()
	ctx, cancel := context.WithCancel(context.Background())
	conn := testMapWSConn{t: t, cancel: cancel}
	id, err := game.Game.UserConn(&conn)
	if err != nil {
		conn.Close()
		t.Fatal(err)
	}
	defer game.Game.UserCloseConn(id)
	game.Game.UserAction(id, "SubscribeMap", &model.MsgSubscribeMap{Name: "Lorencia"})
	<-ctx.Done()
}

func TestWSPlayerLoginAndCharacterList(t *testing.T) {
	game.Game.Start()
	defer game.Game.Close()

	var suffix [3]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	accountName := fmt.Sprintf("w%x", suffix)
	account := &model.Account{
		Name:      accountName,
		Password:  "secret",
		UserEmail: accountName + "@example.invalid",
	}
	if err := model.DB.CreateAccount(account); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := model.DB.Where("name = ?", accountName).Delete(&model.Account{}).Error; err != nil {
			t.Errorf("delete test account: %v", err)
		}
	})

	conn := &testPlayerWSConn{t: t, events: make(chan map[string]any, 16)}
	id, err := game.Game.PlayerConn(conn)
	if err != nil {
		t.Fatal(err)
	}
	defer game.Game.PlayerCloseConn(id)

	connectEvt := waitWSEvent(t, conn.events, "ConnectReply")
	connectOut := connectEvt["out"].(map[string]any)
	if connectOut["result"] != float64(1) {
		t.Fatalf("ConnectReply = %v", connectOut)
	}

	if err := WSHandle.Handle(id, "UnknownAction", []byte("{}")); err == nil {
		t.Fatal("expected error for unknown action")
	}

	// Wrong password
	wrongLogin, _ := json.Marshal(map[string]any{"account": accountName, "password": "bad"})
	if err := WSHandle.Handle(id, "Login", wrongLogin); err != nil {
		t.Fatal(err)
	}
	loginFail := waitWSEvent(t, conn.events, "LoginReply")
	if loginFail["out"].(map[string]any)["result"] != float64(0) {
		t.Fatalf("wrong password LoginReply = %v, want result=0", loginFail)
	}

	// Correct password on same connection
	okLogin, _ := json.Marshal(map[string]any{"account": accountName, "password": "secret"})
	if err := WSHandle.Handle(id, "Login", okLogin); err != nil {
		t.Fatal(err)
	}
	loginOK := waitWSEvent(t, conn.events, "LoginReply")
	if loginOK["out"].(map[string]any)["result"] != float64(1) {
		t.Fatalf("valid LoginReply = %v, want result=1", loginOK)
	}

	// Fetch character list after login
	if err := WSHandle.Handle(id, "GetCharacterList", []byte("{}")); err != nil {
		t.Fatal(err)
	}
	listEvt := waitWSEvent(t, conn.events, "GetCharacterListReply")
	if _, ok := listEvt["out"].(map[string]any)["character_list"]; !ok {
		t.Fatalf("GetCharacterListReply missing character_list: %v", listEvt)
	}

	// Logout back to server select from character select (ConnectStateLogged)
	if err := WSHandle.Handle(id, "Logout", []byte(`{"flag":2}`)); err != nil {
		t.Fatal(err)
	}
	logoutEvt := waitWSEvent(t, conn.events, "LogoutReply")
	if logoutEvt["out"].(map[string]any)["flag"] != float64(2) {
		t.Fatalf("LogoutReply = %v, want flag=2", logoutEvt)
	}

	// Re-login on the same connection after returning to connected state
	if err := WSHandle.Handle(id, "Login", okLogin); err != nil {
		t.Fatal(err)
	}
	reLoginOK := waitWSEvent(t, conn.events, "LoginReply")
	if reLoginOK["out"].(map[string]any)["result"] != float64(1) {
		t.Fatalf("re-login LoginReply = %v, want result=1", reLoginOK)
	}
}
