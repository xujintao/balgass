package handle

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/xujintao/balgass/src/server-game/conf"
	"github.com/xujintao/balgass/src/server-game/game"
	"github.com/xujintao/balgass/src/server-game/game/model"
)

func init() {
	HTTPHandle.init()
}

var HTTPHandle httpHandle

type httpHandle struct {
	*gin.Engine
	validate *validator.Validate
	commands map[string]*command
}

func (h *httpHandle) init() {
	gin.SetMode(gin.ReleaseMode)
	if conf.Server.Debug {
		gin.SetMode(gin.DebugMode)
	}
	h.Engine = gin.Default()
	h.validate = validator.New()
	h.commands = make(map[string]*command)
	for _, cmd := range commands {
		h.commands[cmd.Action] = cmd
	}
	h.GET("/api/game/play", h.handlePlay)
	h.GET("/api/game/watch", h.handleWatch)
	h.POST("/api/game/command", h.handleCommand, h.handleErr)
}

func (h *httpHandle) handlePlay(c *gin.Context) {
	handlePlay(c.Writer, c.Request)
}

func (h *httpHandle) handleWatch(c *gin.Context) {
	handleWatch(c.Writer, c.Request)
}

func (h *httpHandle) handleCommand(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32*1024)
	type commandRequest struct {
		Action string          `json:"action" validate:"required"`
		In     json.RawMessage `json:"in"`
	}
	req := commandRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.setErr(c, CommandBind, err)
		return
	}
	if err := h.validate.Struct(&req); err != nil {
		h.setErr(c, CommandValidate, err)
		return
	}
	var cmd *command
	var ok bool
	if cmd, ok = h.commands[req.Action]; !ok {
		c.JSON(http.StatusBadRequest, gin.H{"message": "unknown command"})
		return
	}
	in := reflect.New(reflect.TypeOf(cmd.In).Elem()).Interface()
	data := req.In
	if len(data) == 0 {
		data = []byte("{}")
	}
	if err := json.Unmarshal(data, in); err != nil {
		h.setErr(c, CommandInInvalid, err)
		return
	}
	out, err := game.Game.Command(req.Action, in)
	if err != nil {
		h.setErr(c, CommandExec, err)
		return
	}
	c.JSON(200, gin.H{
		"action": req.Action,
		"out":    out,
	})
}

func (h *httpHandle) setErr(c *gin.Context, service int, err error) {
	defer c.Next()
	err = MakeError(service, err)
	c.Set("err", err)
	c.Set("path", c.FullPath())
}

func (h *httpHandle) handleErr(c *gin.Context) {
	defer c.Next()
	err, ok := c.Get("err")
	if ok {
		ce := err.(*ConfigError)
		path, _ := c.Get("path")
		slog.Error("http", "path", path.(string), "description", ce.Description, "err", ce.Error())
		payload := gin.H{
			"message": ce.Description,
		}
		if ce.ErrorCode != "" {
			payload["code"] = ce.ErrorCode
		}
		c.JSON(ce.Code, payload)
	}
}

type command struct {
	Action string `json:"action"`
	In     any    `json:"in"`
}

var commands = [...]*command{
	{"CreateAccount", (*model.Account)(nil)},
	{"GetAccountList", (*model.Account)(nil)},
	{"IssueLoginTicket", (*model.MsgIssueLoginTicket)(nil)},
	{"DeleteAccount", (*model.Account)(nil)},
	{"AddBot", (*model.MsgAddBot)(nil)},
	{"DeleteBot", (*model.MsgDeleteBot)(nil)},
}
