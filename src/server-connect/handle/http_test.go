package handle

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/xujintao/balgass/src/c1c2"
	"github.com/xujintao/balgass/src/server-connect/service"
	"github.com/xujintao/balgass/src/server-connect/service/model"
)

func TestHTTPCommandRequests(t *testing.T) {
	for _, tc := range []struct {
		name, method, path, body string
		want                     int
	}{
		{"get server list empty in", http.MethodPost, "/api/connect/command", `{"action":"GetServerList"}`, http.StatusOK},
		{"get server list object in", http.MethodPost, "/api/connect/command", `{"action":"GetServerList","in":{}}`, http.StatusOK},
		{"get server code 0", http.MethodPost, "/api/connect/command", `{"action":"GetServer","in":{"code":0}}`, http.StatusOK},
		{"get server code 1", http.MethodPost, "/api/connect/command", `{"action":"GetServer","in":{"code":1}}`, http.StatusOK},
		{"get server default code 0", http.MethodPost, "/api/connect/command", `{"action":"GetServer","in":{}}`, http.StatusOK},
		{"get server negative code", http.MethodPost, "/api/connect/command", `{"action":"GetServer","in":{"code":-1}}`, http.StatusBadRequest},
		{"get server out of range code", http.MethodPost, "/api/connect/command", `{"action":"GetServer","in":{"code":70000}}`, http.StatusBadRequest},
		{"get server invalid in type", http.MethodPost, "/api/connect/command", `{"action":"GetServer","in":[]}`, http.StatusBadRequest},
		{"get server not found", http.MethodPost, "/api/connect/command", `{"action":"GetServer","in":{"code":99}}`, http.StatusNotFound},
		{"unknown command", http.MethodPost, "/api/connect/command", `{"action":"Unknown"}`, http.StatusBadRequest},
		{"missing action", http.MethodPost, "/api/connect/command", `{"in":{}}`, http.StatusBadRequest},
		{"invalid json", http.MethodPost, "/api/connect/command", `{`, http.StatusBadRequest},
		{"method not allowed", http.MethodGet, "/api/connect/command", ``, http.StatusMethodNotAllowed},
		{"legacy route", http.MethodPost, "/api/command", `{}`, http.StatusNotFound},
		{"unknown route", http.MethodPost, "/api/servers", `{}`, http.StatusNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			resp := httptest.NewRecorder()
			HTTPHandle.ServeHTTP(resp, req)
			if resp.Code != tc.want {
				t.Fatalf("status = %d, want %d; body = %s", resp.Code, tc.want, resp.Body.String())
			}
		})
	}
}

func TestHTTPCommandResponses(t *testing.T) {
	// Register a hidden server to verify HTTP endpoints exclude invisible servers.
	hidden := registrationWithVisible(2, 0x50, 0, "Hidden", "http://localhost:8083", 56902, 0)
	C1C2Handle.HandleUDP(&c1c2.Request{Body: hidden}, nil)
	t.Cleanup(func() {
		service.Service.ServerAction("Unregister", &model.MsgUnregister{Code: 2})
	})
	time.Sleep(50 * time.Millisecond)

	// GetServerList
	listReq := httptest.NewRequest(http.MethodPost, "/api/connect/command", strings.NewReader(`{"action":"GetServerList","in":{}}`))
	listReq.Header.Set("Content-Type", "application/json")
	listResp := httptest.NewRecorder()
	HTTPHandle.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("GetServerList status = %d, want 200; body = %s", listResp.Code, listResp.Body.String())
	}
	var listResult struct {
		Action string                      `json:"action"`
		Out    model.MsgGetServerListReply `json:"out"`
	}
	if err := json.Unmarshal(listResp.Body.Bytes(), &listResult); err != nil {
		t.Fatal(err)
	}
	if listResult.Action != "GetServerList" || len(listResult.Out.ServerList) != 2 {
		t.Fatalf("unexpected GetServerList response: %s", listResp.Body.String())
	}
	if *listResult.Out.ServerList[0] != (model.ServerState{Code: 0, Name: "Test 0", Percent: 0x30, Type_: 0}) ||
		*listResult.Out.ServerList[1] != (model.ServerState{Code: 1, Name: "Test 1", Percent: 0x40, Type_: 1}) {
		t.Fatalf("unexpected server list items: %+v", listResult.Out.ServerList)
	}

	// GetServer for visible server
	serverReq := httptest.NewRequest(http.MethodPost, "/api/connect/command", strings.NewReader(`{"action":"GetServer","in":{"code":1}}`))
	serverReq.Header.Set("Content-Type", "application/json")
	serverResp := httptest.NewRecorder()
	HTTPHandle.ServeHTTP(serverResp, serverReq)
	if serverResp.Code != http.StatusOK {
		t.Fatalf("GetServer status = %d, want 200; body = %s", serverResp.Code, serverResp.Body.String())
	}
	var rawServerResult struct {
		Action string `json:"action"`
		Out    struct {
			Server map[string]any `json:"server"`
		} `json:"out"`
	}
	if err := json.Unmarshal(serverResp.Body.Bytes(), &rawServerResult); err != nil {
		t.Fatal(err)
	}
	if rawServerResult.Action != "GetServer" || len(rawServerResult.Out.Server) != 3 ||
		rawServerResult.Out.Server["code"] != float64(1) ||
		rawServerResult.Out.Server["name"] != "Test 1" ||
		rawServerResult.Out.Server["url"] != "http://localhost:8082" {
		t.Fatalf("unexpected GetServer response: %s", serverResp.Body.String())
	}

	// GetServer for hidden server returns 404
	hiddenReq := httptest.NewRequest(http.MethodPost, "/api/connect/command", strings.NewReader(`{"action":"GetServer","in":{"code":2}}`))
	hiddenReq.Header.Set("Content-Type", "application/json")
	hiddenResp := httptest.NewRecorder()
	HTTPHandle.ServeHTTP(hiddenResp, hiddenReq)
	if hiddenResp.Code != http.StatusNotFound {
		t.Fatalf("hidden GetServer status = %d, want 404; body = %s", hiddenResp.Code, hiddenResp.Body.String())
	}
}

func registrationWithVisible(code int, percent byte, type_ byte, name, rawURL string, port int, visible byte) []byte {
	buf := []byte{0x01, 0x00, byte(code), byte(code >> 8), percent, type_}
	var ip [16]byte
	copy(ip[:], "127.0.0.1")
	buf = append(buf, ip[:]...)
	buf = append(buf, byte(port), byte(port>>8), visible, byte(len(name)))
	buf = append(buf, name...)
	buf = append(buf, byte(len(rawURL)))
	return append(buf, rawURL...)
}
