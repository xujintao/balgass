package game

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/xujintao/balgass/src/server-game/conf"
	"github.com/xujintao/balgass/src/server-game/game/model"
	"github.com/xujintao/balgass/src/server-game/game/object"
)

type conn struct {
	t      *testing.T
	cancel context.CancelFunc
}

func (c *conn) Addr() string {
	return "test"
}

func (c *conn) Write(msg any) error {
	name := reflect.TypeOf(msg).String()
	switch name {
	case "*model.MsgConnectReply":
		fmt.Println("connect succeeded")
	case "*model.MsgTest":
		c.cancel()
	default:
		c.t.Error("invalid msg")
	}
	return nil
}

func (c *conn) Close() error {
	return nil
}

func TestGame(t *testing.T) {
	defer startGameWithoutFixture(t)()

	ctx, cancel := context.WithCancel(context.Background())
	conn := conn{
		t:      t,
		cancel: cancel,
	}
	msg := model.MsgTest{}

	// player
	id, err := Game.PlayerConn(&conn)
	if err != nil {
		t.Error(err)
	}
	Game.PlayerAction(id, "Test", &msg)
	<-ctx.Done()
	Game.PlayerCloseConn(id)

	// user
	id, err = Game.UserConn(&conn)
	if err != nil {
		t.Error(err)
	}
	Game.UserAction(id, "Test", &msg)
	<-ctx.Done()
	Game.UserCloseConn(id)
}

func TestPlayerActionPolicyAllow(t *testing.T) {
	tests := []struct {
		name   string
		policy playerActionPolicy
		state  object.ConnectState
		want   bool
	}{
		{
			name:   "all phases command allows connected state",
			policy: signPhase | charPhase | playPhase,
			state:  object.ConnectStateConnected,
			want:   true,
		},
		{
			name:   "all phases command allows logged state",
			policy: signPhase | charPhase | playPhase,
			state:  object.ConnectStateLogged,
			want:   true,
		},
		{
			name:   "all phases command allows playing state",
			policy: signPhase | charPhase | playPhase,
			state:  object.ConnectStatePlaying,
			want:   true,
		},
		{
			name:   "sign command allows connected state",
			policy: signPhase,
			state:  object.ConnectStateConnected,
			want:   true,
		},
		{
			name:   "sign command rejects logged state",
			policy: signPhase,
			state:  object.ConnectStateLogged,
			want:   false,
		},
		{
			name:   "char command rejects connected state",
			policy: charPhase,
			state:  object.ConnectStateConnected,
			want:   false,
		},
		{
			name:   "char command allows logged state",
			policy: charPhase,
			state:  object.ConnectStateLogged,
			want:   true,
		},
		{
			name:   "char command rejects playing state",
			policy: charPhase,
			state:  object.ConnectStatePlaying,
			want:   false,
		},
		{
			name:   "logout command rejects connected state",
			policy: charPhase | playPhase,
			state:  object.ConnectStateConnected,
			want:   false,
		},
		{
			name:   "logout command allows logged state",
			policy: charPhase | playPhase,
			state:  object.ConnectStateLogged,
			want:   true,
		},
		{
			name:   "logout command allows playing state",
			policy: charPhase | playPhase,
			state:  object.ConnectStatePlaying,
			want:   true,
		},
		{
			name:   "world command rejects logged state",
			policy: playPhase,
			state:  object.ConnectStateLogged,
			want:   false,
		},
		{
			name:   "world command allows playing state",
			policy: playPhase,
			state:  object.ConnectStatePlaying,
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.policy.allow(tt.state); got != tt.want {
				t.Fatalf("allow(%v) = %v, want %v", tt.state, got, tt.want)
			}
		})
	}
}

func TestPlayerActionPolicies(t *testing.T) {
	if len(playerActionPolicies) == 0 {
		t.Fatal("playerActionPolicies should not be empty")
	}
	objType := reflect.TypeOf((*object.Object)(nil))
	for action, policy := range playerActionPolicies {
		if policy == 0 {
			t.Fatalf("action %q has empty policy", action)
		}
		if _, ok := objType.MethodByName(action); !ok {
			t.Fatalf("action %q has policy %s but no matching method on *object.Object", action, policy)
		}
	}
}

func TestPlayerActionAuth(t *testing.T) {
	defer startGameWithoutFixture(t)()

	ctx, cancel := context.WithCancel(context.Background())
	conn := conn{
		t:      t,
		cancel: cancel,
	}
	id, err := Game.PlayerConn(&conn)
	if err != nil {
		t.Error(err)
		return
	}
	defer Game.PlayerCloseConn(id)

	Game.PlayerAction(id, "MissingPolicy", &model.MsgEmpty{})
	Game.PlayerAction(id, "Logout", &model.MsgLogout{Flag: 2})
	Game.PlayerAction(id, "Test", &model.MsgTest{})
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("connected player should pass Test after rejecting unauthorized actions")
	}
}

func startGameWithoutFixture(t *testing.T) func() {
	t.Helper()
	pathCommon := conf.Server.PathCommon
	conf.Server.PathCommon = t.TempDir()
	Game.Start()
	return func() {
		Game.Close()
		conf.Server.PathCommon = pathCommon
	}
}
