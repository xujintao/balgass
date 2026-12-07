package server

import (
	"log/slog"
	"sort"
	"time"

	"github.com/xujintao/balgass/src/server-connect/service/model"
)

func init() {
	ServerManager.init()
}

var ServerManager serverManager

type server struct {
	Config *model.ServerConfig
	State  model.ServerState
	t      *time.Timer
}

type actioner interface {
	ServerAction(string, any)
}

type serverManager struct {
	servers  map[int]*server
	actioner actioner
}

func (m *serverManager) init() {
	m.servers = make(map[int]*server)
}

func (m *serverManager) RegisterActioner(actioner actioner) {
	m.actioner = actioner
}

func (m *serverManager) Register(msg *model.MsgRegister) {
	if s, ok := m.servers[msg.Code]; !ok {
		config := &msg.Config
		t := time.AfterFunc(5*time.Second, func() {
			m.actioner.ServerAction("Unregister", &model.MsgUnregister{Code: config.Code})
		})
		m.servers[msg.Code] = &server{
			Config: config,
			State:  msg.ServerState,
			t:      t,
		}
		slog.Info("server online",
			"code", config.Code,
			"name", config.Name,
			"host", config.Host,
			"port", config.Port,
			"visible", config.Visible)
	} else {
		s.Config = &msg.Config
		s.State = msg.ServerState
		s.t.Reset(5 * time.Second)
	}
}

func (m *serverManager) Unregister(msg *model.MsgUnregister) {
	if s, ok := m.servers[msg.Code]; ok {
		s.t.Stop()
		delete(m.servers, msg.Code)
		config := s.Config
		slog.Info("server offline",
			"code", config.Code,
			"name", config.Name,
			"host", config.Host,
			"port", config.Port,
			"visible", config.Visible)
	}
}

func (m *serverManager) GetServerList() []*model.ServerState {
	list := make([]*model.ServerState, 0, len(m.servers))
	for _, s := range m.servers {
		if s.Config.Visible {
			list = append(list, &s.State)
		}
	}
	sort.Sort(model.ServerStateSlice(list))
	return list
}

func (m *serverManager) GetServer(code int) *model.ServerConfig {
	s, ok := m.servers[code]
	if !ok {
		return nil
	}
	return s.Config
}
