package handle

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"reflect"

	"github.com/gorilla/websocket"
	"github.com/xujintao/balgass/src/server-game/game"
	"github.com/xujintao/balgass/src/server-game/game/model"
)

const wsMaxMessageBytes = 64 * 1024

func init() {
	WSHandle.init()
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type wsRequest struct {
	Action string          `json:"action"`
	In     json.RawMessage `json:"in"`
}

func clientAddr(r *http.Request) string {
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}
	return r.RemoteAddr
}

func handlePlay(w http.ResponseWriter, r *http.Request) {
	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("upgrader.Upgrade", "err", err)
		return
	}
	c.SetReadLimit(wsMaxMessageBytes)
	addr := clientAddr(r)
	conn := &wsConn{Conn: c, addr: addr}
	id, err := WSHandle.OnConn(conn)
	if err != nil {
		c.Close()
		return
	}
	defer WSHandle.OnClose(id)
	for {
		var req wsRequest
		if err := c.ReadJSON(&req); err != nil {
			slog.Error("conn.ReadJSON", "err", err, "addr", addr)
			return
		}
		if req.Action == "" {
			slog.Error("websocket request has no action field", "addr", addr)
			continue
		}
		data := req.In
		if len(data) == 0 {
			data = []byte("{}")
		}
		if err := WSHandle.Handle(id, req.Action, data); err != nil {
			slog.Error("WSHandle.Handle", "err", err, "action", req.Action, "addr", addr)
		}
	}
}

func handleWatch(w http.ResponseWriter, r *http.Request) {
	c, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("upgrader.Upgrade", "err", err)
		return
	}
	c.SetReadLimit(wsMaxMessageBytes)
	addr := clientAddr(r)
	conn := &wsConn{Conn: c, addr: addr}
	id, err := game.Game.UserConn(conn)
	if err != nil {
		c.Close()
		return
	}
	defer game.Game.UserCloseConn(id)
	for {
		var req wsRequest
		if err := c.ReadJSON(&req); err != nil {
			slog.Error("watch conn.ReadJSON", "err", err, "addr", addr)
			return
		}
		if req.Action != "SubscribeMap" {
			slog.Error("invalid watch websocket request", "action", req.Action, "addr", addr)
			continue
		}
		data := req.In
		if len(data) == 0 {
			data = []byte("{}")
		}
		var msg model.MsgSubscribeMap
		if err := json.Unmarshal(data, &msg); err != nil {
			slog.Error("watch json.Unmarshal", "err", err, "addr", addr)
			continue
		}
		game.Game.UserAction(id, req.Action, &msg)
	}
}

var WSHandle wsHandle

type wsHandle struct {
	wsIns  map[string]*wsIn
	wsOuts map[any]*wsOut
}

func (h *wsHandle) init() {
	// ingress
	h.wsIns = make(map[string]*wsIn, len(wsIns))
	for _, v := range wsIns {
		h.wsIns[v.action] = v
	}
	// egress
	h.wsOuts = make(map[any]*wsOut, len(wsOuts))
	for _, v := range wsOuts {
		t := reflect.TypeOf(v.msg)
		if t.Kind() != reflect.Ptr {
			slog.Error("wsOut msg field must be a pointer", "action", v.action)
			os.Exit(1)
		}
		h.wsOuts[t] = v
	}
}

type wsConn struct {
	*websocket.Conn
	addr string
}

func (c *wsConn) Addr() string {
	return c.addr
}

func (c *wsConn) Write(msg any) error {
	reply, err := WSHandle.marshal(msg)
	if err != nil {
		slog.Error("(*wsConn).Write WSHandle.marshal", "err", err)
		return err
	}
	if err := c.WriteJSON(reply); err != nil {
		slog.Error("(*wsConn).Write c.WriteJSON", "err", err)
		return err
	}
	return nil
}

func (h *wsHandle) OnConn(conn *wsConn) (int, error) {
	return game.Game.PlayerConn(conn)
}

func (h *wsHandle) OnClose(id int) {
	game.Game.PlayerCloseConn(id)
}

func (h *wsHandle) Handle(id int, action string, data []byte) error {
	api, ok := h.wsIns[action]
	if !ok {
		return fmt.Errorf("invalid websocket action: %s", action)
	}
	msg := reflect.New(reflect.TypeOf(api.msg).Elem()).Interface()
	if err := json.Unmarshal(data, msg); err != nil {
		return fmt.Errorf("invalid %s payload: %w", action, err)
	}
	game.Game.PlayerAction(id, api.action, msg)
	return nil
}

func (h *wsHandle) marshal(msg any) (map[string]any, error) {
	v := reflect.ValueOf(msg)
	t := v.Type()
	api, ok := h.wsOuts[t]
	if !ok {
		return nil, fmt.Errorf("%s has not yet been registered to wsOuts table", t.String())
	}
	return map[string]any{
		"action": api.action,
		"out":    msg,
	}, nil
}

type wsIn struct {
	action string
	msg    any
}

type wsOut struct {
	action string
	msg    any
}

var wsIns = [...]*wsIn{
	{"KeepLive", (*model.MsgKeepLive)(nil)},
	{"LoginWithTicket", (*model.MsgLoginWithTicket)(nil)},
	{"Logout", (*model.MsgLogout)(nil)},
	{"GetCharacterList", (*model.MsgEmpty)(nil)},
	{"CreateCharacter", (*model.MsgCreateCharacter)(nil)},
	{"DeleteCharacter", (*model.MsgDeleteCharacter)(nil)},
	{"LoadCharacter", (*model.MsgLoadCharacter)(nil)},
	{"MapDataLoadingOK", (*model.MsgEmpty)(nil)},
	{"Move", (*model.MsgMove)(nil)},
	{"SetPosition", (*model.MsgSetPosition)(nil)},
	{"Action", (*model.MsgAction)(nil)},
}

var wsOuts = [...]*wsOut{
	{"HandleErrorReply", (*model.MsgHandleErrorReply)(nil)},
	{"SubscribeMapReply", (*model.MsgSubscribeMapReply)(nil)},
	{"ConnectReply", (*model.MsgConnectReply)(nil)},
	{"LoginReply", (*model.MsgLoginReply)(nil)},
	{"LogoutReply", (*model.MsgLogoutReply)(nil)},
	{"EnableCharacterClassReply", (*model.MsgEnableCharacterClassReply)(nil)},
	{"ResetCharacterReply", (*model.MsgResetCharacterReply)(nil)},
	{"ResetGameReply", (*model.MsgResetGameReply)(nil)},
	{"GetCharacterListReply", (*model.MsgGetCharacterListReply)(nil)},
	{"CreateCharacterReply", (*model.MsgCreateCharacterReply)(nil)},
	{"DeleteCharacterReply", (*model.MsgDeleteCharacterReply)(nil)},
	{"LoadCharacterReply", (*model.MsgLoadCharacterReply)(nil)},
	{"ReloadCharacterReply", (*model.MsgReloadCharacterReply)(nil)},
	{"MiniMapReply", (*model.MsgMiniMapReply)(nil)},
	{"WeatherReply", (*model.MsgWeatherReply)(nil)},
	{"EventStateReply", (*model.MsgEventStateReply)(nil)},
	{"ItemListReply", (*model.MsgItemListReply)(nil)},
	{"SkillListReply", (*model.MsgSkillListReply)(nil)},
	{"MasterDataReply", (*model.MsgMasterDataReply)(nil)},
	{"MasterSkillListReply", (*model.MsgMasterSkillListReply)(nil)},
	{"MuKeyReply", (*model.MsgMuKeyReply)(nil)},
	{"MuBotReply", (*model.MsgMuBotReply)(nil)},
	{"AttackSpeedReply", (*model.MsgAttackSpeedReply)(nil)},
	{"HPReply", (*model.MsgHPReply)(nil)},
	{"MPReply", (*model.MsgMPReply)(nil)},
	{"CreateViewportPlayerReply", (*model.MsgCreateViewportPlayerReply)(nil)},
	{"CreateViewportMonsterReply", (*model.MsgCreateViewportMonsterReply)(nil)},
	{"CreateViewportItemReply", (*model.MsgCreateViewportItemReply)(nil)},
	{"DestroyViewportObjectReply", (*model.MsgDestroyViewportObjectReply)(nil)},
	{"DestroyViewportItemReply", (*model.MsgDestroyViewportItemReply)(nil)},
	{"MoveReply", (*model.MsgMoveReply)(nil)},
	{"SetPositionReply", (*model.MsgSetPositionReply)(nil)},
	{"TeleportReply", (*model.MsgTeleportReply)(nil)},
	{"MapMoveReply", (*model.MsgMapMoveReply)(nil)},
	{"EffectStateReply", (*model.MsgEffectStateReply)(nil)},
	{"EffectReply", (*model.MsgEffectReply)(nil)},
	{"ChatReply", (*model.MsgChatReply)(nil)},
	{"ActionReply", (*model.MsgActionReply)(nil)},
	{"AttackDamageReply", (*model.MsgAttackDamageReply)(nil)},
	{"AttackHPReply", (*model.MsgAttackHPReply)(nil)},
	{"AttackDieReply", (*model.MsgAttackDieReply)(nil)},
	{"AttackEffectReply", (*model.MsgAttackEffectReply)(nil)},
	{"ExperienceReply", (*model.MsgExperienceReply)(nil)},
	{"LevelUpReply", (*model.MsgLevelUpReply)(nil)},
	{"ServerCMDReply", (*model.MsgServerCMDReply)(nil)},
}
