package cmd

import (
	"errors"

	"github.com/xujintao/balgass/src/server-connect/service/model"
	"github.com/xujintao/balgass/src/server-connect/service/server"
)

var (
	ErrInvalidInput   = errors.New("invalid input")
	ErrServerNotFound = errors.New("server not found")
)

var Command command

type command struct{}

func (*command) GetServerList(msg *model.MsgGetServerList) (*model.MsgGetServerListReply, error) {
	return &model.MsgGetServerListReply{
		ServerList: server.ServerManager.GetServerList(),
	}, nil
}

func (*command) GetServer(msg *model.MsgGetServer) (*model.MsgGetServerReply, error) {
	if msg == nil || msg.Code < 0 || msg.Code > 65535 {
		return nil, ErrInvalidInput
	}
	server := server.ServerManager.GetServer(msg.Code)
	if server == nil || !server.Visible {
		return nil, ErrServerNotFound
	}
	return &model.MsgGetServerReply{
		Server: *server,
	}, nil
}
