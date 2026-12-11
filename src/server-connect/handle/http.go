package handle

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"reflect"

	"github.com/xujintao/balgass/src/server-connect/service"
	"github.com/xujintao/balgass/src/server-connect/service/cmd"
	"github.com/xujintao/balgass/src/server-connect/service/model"
)

func init() {
	HTTPHandle.init()
}

var HTTPHandle httpHandle

type httpHandle struct {
	mux      *http.ServeMux
	commands map[string]*command
}

func (h *httpHandle) init() {
	h.commands = make(map[string]*command, len(commands))
	for _, cmd := range commands {
		h.commands[cmd.Action] = cmd
	}
	h.mux = http.NewServeMux()
	h.mux.HandleFunc("/api/connect/command", h.handleCommand)
}

func (h *httpHandle) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

func (h *httpHandle) handleCommand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"message": "method not allowed",
		})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32*1024)
	type commandRequest struct {
		Action string          `json:"action"`
		In     json.RawMessage `json:"in"`
	}
	var req commandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("http", "path", r.URL.Path, "description", "command body failed", "err", err)
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "command body failed",
		})
		return
	}
	if req.Action == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "command validate failed",
		})
		return
	}
	c, ok := h.commands[req.Action]
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "unknown command",
		})
		return
	}
	in := reflect.New(reflect.TypeOf(c.In).Elem()).Interface()
	data := req.In
	if len(data) == 0 {
		data = []byte("{}")
	}
	if err := json.Unmarshal(data, in); err != nil {
		slog.Error("http", "path", r.URL.Path, "description", "command in field is invalid", "err", err)
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"message": "command in field is invalid",
		})
		return
	}
	out, err := service.Service.Command(req.Action, in)
	if err != nil {
		if errors.Is(err, cmd.ErrInvalidInput) {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"message": "command in field is invalid",
			})
			return
		}
		if errors.Is(err, cmd.ErrServerNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"message": "server not found",
			})
			return
		}
		slog.Error("http", "path", r.URL.Path, "description", "command exec failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"message": "command exec failed",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"action": req.Action,
		"out":    out,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("http encode response failed", "err", err)
	}
}

type command struct {
	Action string `json:"action"`
	In     any    `json:"in"`
}

var commands = [...]*command{
	{"GetServerList", (*model.MsgGetServerList)(nil)},
	{"GetServer", (*model.MsgGetServer)(nil)},
}
