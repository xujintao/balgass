package game

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/xujintao/balgass/src/server-game/conf"
	"github.com/xujintao/balgass/src/server-game/game/bot"
	"github.com/xujintao/balgass/src/server-game/game/cmd"
	"github.com/xujintao/balgass/src/server-game/game/event"
	_ "github.com/xujintao/balgass/src/server-game/game/event/invasion"
	_ "github.com/xujintao/balgass/src/server-game/game/event/monstergroup"
	_ "github.com/xujintao/balgass/src/server-game/game/event/santa"
	_ "github.com/xujintao/balgass/src/server-game/game/event/whitewizard"
	"github.com/xujintao/balgass/src/server-game/game/maps"
	"github.com/xujintao/balgass/src/server-game/game/model"
	"github.com/xujintao/balgass/src/server-game/game/object"
	"github.com/xujintao/balgass/src/server-game/game/object/monster"
	"github.com/xujintao/balgass/src/server-game/game/object/player"
)

func init() {
	Game.init()
}

var Game game

type game struct {
	serverRegisterChan         chan *model.MsgServerRegister
	playerConnRequestChan      chan *connRequest
	playerCloseConnRequestChan chan *closeConnRequest
	playerActionChan           chan *actionRequest
	userConnRequestChan        chan *connRequest
	userCloseConnRequestChan   chan *closeConnRequest
	userActionChan             chan *actionRequest
	commandRequestChan         chan *commandRequest
	cancel                     context.CancelFunc
}

func (g *game) init() {
	g.serverRegisterChan = make(chan *model.MsgServerRegister, 100)
	g.playerConnRequestChan = make(chan *connRequest, 100)
	g.playerCloseConnRequestChan = make(chan *closeConnRequest, 100)
	g.playerActionChan = make(chan *actionRequest, 1000)
	g.userConnRequestChan = make(chan *connRequest, 100)
	g.userCloseConnRequestChan = make(chan *closeConnRequest, 100)
	g.userActionChan = make(chan *actionRequest, 1000)
	g.commandRequestChan = make(chan *commandRequest, 100)
	monster.SpawnMonster()
	bot.BotManager.Register(g)
}

func (g *game) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	g.cancel = cancel
	go func() {
		addr := fmt.Sprintf("%s:%d",
			conf.Server.ConnectServerHost,
			conf.Server.ConnectServerPort)
		c, err := net.Dial("udp", addr)
		if err != nil {
			slog.Error("net.Dial", "err", err, "addr", addr)
			os.Exit(1)
		}
		for {
			select {
			case serverRegister := <-g.serverRegisterChan:
				serverRegister.Code = conf.Server.Code
				serverRegister.Host = conf.Server.Host
				serverRegister.Port = conf.Server.Port
				serverRegister.URL = conf.Server.HTTPURL
				serverRegister.Visible = conf.Server.Visible
				serverRegister.Name = conf.Server.Name
				nonPVP := 0
				if conf.Server.NonPVP {
					nonPVP = 1
				}
				serverRegister.Type_ = nonPVP
				data, err := serverRegister.Marshal()
				if err != nil {
					slog.Error("serverRegister.Marshal", "err", err, "serverRegister", serverRegister)
					break
				}
				frame := []byte{0xC1, byte(len(data) + 3), 0x01}
				frame = append(frame, data...)
				if _, err := c.Write(frame); err != nil {
					slog.Error("c.Write", "err", err)
				}
			case <-ctx.Done():
				// todo
				return
			}
		}
	}()
	go func() {
		t100ms := time.NewTicker(time.Millisecond * 100)
		cnt := 0
		for {
			select {
			// player
			case connReq := <-g.playerConnRequestChan:
				conn := connReq.Conn
				id, err := player.NewPlayer(conn, g)
				connResp := connResponse{id: id, err: err}
				connReq.connResponseChan <- &connResp
			case closeConnReq := <-g.playerCloseConnRequestChan:
				id := closeConnReq.id
				object.ObjectManager.DeletePlayer(id)
				closeConnReq.closeConnResponseChan <- struct{}{}
			case playerAction := <-g.playerActionChan:
				id := playerAction.id
				action := playerAction.action
				msg := playerAction.msg
				player := object.ObjectManager.GetObject(id)
				if player == nil {
					break
				}
				if !authPlayerAction(id, action, player.ConnectState) {
					break
				}
				// player.Chat(msg)
				t := reflect.TypeOf(player)
				if _, ok := t.MethodByName(action); !ok {
					slog.Error("player has no action", "action", action)
					break
				}
				in := []reflect.Value{reflect.ValueOf(msg)}
				reflect.ValueOf(player).MethodByName(action).Call(in)
			// user
			case connReq := <-g.userConnRequestChan:
				conn := connReq.Conn
				id, err := object.ObjectManager.AddUser(conn)
				connResp := connResponse{id: id, err: err}
				connReq.connResponseChan <- &connResp
			case closeConnReq := <-g.userCloseConnRequestChan:
				id := closeConnReq.id
				object.ObjectManager.DeleteUser(id)
				closeConnReq.closeConnResponseChan <- struct{}{}
			case userAction := <-g.userActionChan:
				id := userAction.id
				action := userAction.action
				msg := userAction.msg
				user := object.ObjectManager.GetUser(id)
				if user == nil {
					break
				}
				// user.Subscribe(msg)
				in := []reflect.Value{reflect.ValueOf(msg)}
				reflect.ValueOf(user).MethodByName(action).Call(in)
			// command
			case commandReq := <-g.commandRequestChan:
				name := commandReq.name
				msg := commandReq.msg
				in := []reflect.Value{reflect.ValueOf(msg)}
				out := reflect.ValueOf(&cmd.Command).MethodByName(name).Call(in)
				commandResp := commandResponse{
					data: out[0].Interface(),
				}
				if ierr := out[1].Interface(); ierr != nil {
					commandResp.err = ierr.(error)
				}
				commandReq.commandResponseChan <- &commandResp
			case <-t100ms.C:
				cnt++
				// fmt.Println(time.Now().Format("2006-01-02 15:04:05.999999"))
				// start := time.Now()
				object.ObjectManager.Process100ms()
				// fmt.Println("100ms", time.Since(start).Milliseconds())
				if cnt%10 == 0 { // 1s
					// start := time.Now()
					maps.MapManager.ProcessWeather(object.ObjectManager.SendWeather)
					object.ObjectManager.Process1000ms()
					event.EventManager.Tick(time.Now())
					maps.MapManager.ClearItemNewDrop()
					maps.MapManager.ExpireItem(time.Now())
					g.serverRegisterChan <- &model.MsgServerRegister{
						Percent: object.ObjectManager.GetPlayerPercent(),
					}
					// fmt.Println("1000ms", time.Since(start).Milliseconds())
				}
			case <-ctx.Done():
				// todo
				return
			}
		}
	}()
	if _, err := g.Command("StartFixture", &model.MsgEmpty{}); err != nil {
		slog.Error("start fixture failed", "err", err)
	}
}

func (g *game) Close() {
	// use command to kick all players and users
	g.Command("OfflineAllObjects", &model.MsgOfflineAllObjects{})
	// check
	for {
		v, _ := g.Command("GetOnlineObjectsNumber", &model.MsgGetOnlineObjectNumber{})
		reply := v.(*model.MsgGetOnlineObjectNumberReply)
		playerNumber := reply.PlayerNumber
		userNumber := reply.UserNumber
		number := playerNumber + userNumber
		slog.Info("online objects", "player", playerNumber, "user", userNumber)
		if number == 0 {
			break
		}
		time.Sleep(1 * time.Second)
	}
	g.Command("DeleteAllBots", &model.MsgEmpty{})
	g.cancel()
}

type connRequest struct {
	object.Conn
	connResponseChan chan *connResponse
}

type connResponse struct {
	id  int
	err error
}

type closeConnRequest struct {
	id                    int
	closeConnResponseChan chan struct{}
}

type playerActionPolicy uint8

const (
	signPhase playerActionPolicy = 1 << iota // ConnectStateConnected
	charPhase                                // ConnectStateLogged
	playPhase                                // ConnectStatePlaying
)

func (p playerActionPolicy) allow(state object.ConnectState) bool {
	switch state {
	case object.ConnectStateConnected:
		return p&signPhase != 0
	case object.ConnectStateLogged:
		return p&charPhase != 0
	case object.ConnectStatePlaying:
		return p&playPhase != 0
	default:
		return false
	}
}

func (p playerActionPolicy) String() string {
	var phases []string
	if p&signPhase != 0 {
		phases = append(phases, "SignPhase")
	}
	if p&charPhase != 0 {
		phases = append(phases, "CharPhase")
	}
	if p&playPhase != 0 {
		phases = append(phases, "PlayPhase")
	}
	if len(phases) == 0 {
		return "None"
	}
	return strings.Join(phases, "|")
}

func authPlayerAction(id int, action string, state object.ConnectState) bool {
	policy := playerActionPolicies[action]
	if !policy.allow(state) {
		slog.Warn("player action unauthorized",
			"player", id,
			"action", action,
			"connect_state", state,
			"policy", policy.String())
		return false
	}
	return true
}

var playerActionPolicies = map[string]playerActionPolicy{
	// Connection / all phases
	"KeepLive": signPhase | charPhase | playPhase,
	"Test":     signPhase | charPhase | playPhase,

	// Account session
	"Login":           signPhase,
	"LoginWithTicket": signPhase,
	"Logout":          charPhase | playPhase,

	// Character select
	"GetCharacterList": charPhase,
	"CreateCharacter":  charPhase,
	"DeleteCharacter":  charPhase,
	"LoadCharacter":    charPhase,
	"CheckCharacter":   charPhase,

	// World
	"Chat":                      playPhase,
	"Whisper":                   playPhase,
	"Action":                    playPhase,
	"UseSkill":                  playPhase,
	"Teleport":                  playPhase,
	"UseSkillAttackMultiTarget": playPhase,
	"UseSkillDuration":          playPhase,
	"PickItem":                  playPhase,
	"DropItem":                  playPhase,
	"MoveItem":                  playPhase,
	"UseItem":                   playPhase,
	"Talk":                      playPhase,
	"CloseTalkWindow":           playPhase,
	"BuyItem":                   playPhase,
	"SellItem":                  playPhase,
	"RepairItem":                playPhase,
	"MuunSystem":                playPhase,
	"CloseWarehouseWindow":      playPhase,
	"MixItems":                  playPhase,
	"CloseChaosBox":             playPhase,
	"MapMove":                   playPhase,
	"DefineMuBot":               playPhase,
	"UsePet":                    playPhase,
	"EnableMuBot":               playPhase,
	"Move":                      playPhase,
	"Attack":                    playPhase,
	"SetPosition":               playPhase,
	"StartPartyNumberPosition":  playPhase,
	"StopPartyNumberPosition":   playPhase,
	"Hack":                      playPhase,
	"AddLevelPoint":             playPhase,
	"MapDataLoadingOK":          playPhase,
	"BattleCoreNotice":          playPhase,
	"DefineMuKey":               playPhase,
	"LearnMasterSkill":          playPhase,
	"AddShadowPhantomBuff":      playPhase,
}

type actionRequest struct {
	id     int
	action string
	msg    any
}

func (g *game) PlayerConn(conn object.Conn) (int, error) {
	connReq := connRequest{
		Conn:             conn,
		connResponseChan: make(chan *connResponse),
	}
	g.playerConnRequestChan <- &connReq
	connResp := <-connReq.connResponseChan
	return connResp.id, connResp.err
}

func (g *game) PlayerCloseConn(id int) {
	closeConnReq := closeConnRequest{
		id:                    id,
		closeConnResponseChan: make(chan struct{}),
	}
	g.playerCloseConnRequestChan <- &closeConnReq
	<-closeConnReq.closeConnResponseChan
}

func (g *game) PlayerAction(id int, action string, msg any) {
	actionReq := actionRequest{
		id:     id,
		action: action,
		msg:    msg,
	}
	g.playerActionChan <- &actionReq
}

func (g *game) UserConn(conn object.Conn) (int, error) {
	connReq := connRequest{
		Conn:             conn,
		connResponseChan: make(chan *connResponse),
	}
	g.userConnRequestChan <- &connReq
	connResp := <-connReq.connResponseChan
	return connResp.id, connResp.err
}

func (g *game) UserCloseConn(id int) {
	closeConnReq := closeConnRequest{
		id:                    id,
		closeConnResponseChan: make(chan struct{}),
	}
	g.userCloseConnRequestChan <- &closeConnReq
	<-closeConnReq.closeConnResponseChan
}

func (g *game) UserAction(id int, action string, msg any) {
	actionReq := actionRequest{
		id:     id,
		action: action,
		msg:    msg,
	}
	g.userActionChan <- &actionReq
}

type commandRequest struct {
	name                string
	msg                 any
	commandResponseChan chan *commandResponse
}

type commandResponse struct {
	data any
	err  error
}

func (g *game) Command(name string, msg any) (any, error) {
	commandReq := commandRequest{
		name:                name,
		msg:                 msg,
		commandResponseChan: make(chan *commandResponse),
	}
	g.commandRequestChan <- &commandReq
	commandResp := <-commandReq.commandResponseChan
	return commandResp.data, commandResp.err
}

// func (g *game) CommandAsync(name string, msg any) {
// 	g.commandRequestChan <- &commandRequest{
// 		name: name,
// 		msg:  msg,
// 	}
// }
