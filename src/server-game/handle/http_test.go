package handle

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xujintao/balgass/src/server-game/game/model"
	"github.com/xujintao/balgass/src/server-game/game/ticket"
)

func TestCommandRequests(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"delete rejects invalid input type", `{"action":"DeleteAccount","in":[]}`, http.StatusBadRequest},
		{"add bot rejects invalid input type", `{"action":"AddBot","in":[]}`, http.StatusBadRequest},
		{"delete bot rejects invalid input type", `{"action":"DeleteBot","in":[]}`, http.StatusBadRequest},
		{"empty email lists all", `{"action":"GetAccountList","in":{}}`, http.StatusOK},
		{"unvalidated email", `{"action":"GetAccountList","in":{"user_email":"invalid"}}`, http.StatusOK},
		{"valid list", `{"action":"GetAccountList","in":{"user_email":"nobody@example.invalid"}}`, http.StatusOK},
		{"create rejects invalid input type", `{"action":"CreateAccount","in":[]}`, http.StatusBadRequest},
		{"unknown command", `{"action":"Unknown"}`, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/game/command", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			response := httptest.NewRecorder()
			HTTPHandle.ServeHTTP(response, request)
			if response.Code != tc.want {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, tc.want, response.Body.String())
			}
		})
	}

	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "/api/accounts"},
		{http.MethodGet, "/api/accounts"},
		{http.MethodDelete, "/api/accounts/1"},
		{http.MethodPost, "/api/bots"},
		{http.MethodDelete, "/api/bots"},
		{http.MethodGet, "/api/game/debug/accounts"},
		{http.MethodPost, "/api/game/debug/ticket"},
	} {
		request := httptest.NewRequest(route.method, route.path, strings.NewReader(`{}`))
		response := httptest.NewRecorder()
		HTTPHandle.ServeHTTP(response, request)
		if response.Code != http.StatusNotFound {
			t.Fatalf("legacy %s %s status = %d, want 404", route.method, route.path, response.Code)
		}
	}
}

func TestCreateAccountCommandResponse(t *testing.T) {
	var suffix [4]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("t%x", suffix)
	email := name + "@example.invalid"
	t.Cleanup(func() {
		if err := model.DB.Where("name = ? AND user_email = ?", name, email).Delete(&model.Account{}).Error; err != nil {
			t.Errorf("delete test account: %v", err)
		}
	})

	body, err := json.Marshal(map[string]any{
		"action": "CreateAccount",
		"in":     map[string]string{"name": name, "password": "secret", "user_email": email},
	})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/game/command", strings.NewReader(string(body)))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	HTTPHandle.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", response.Code, response.Body.String())
	}

	var result struct {
		Action string         `json:"action"`
		Out    map[string]any `json:"out"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Action != "CreateAccount" || len(result.Out) != 3 || result.Out["name"] != name || result.Out["user_email"] != email || result.Out["id"].(float64) <= 0 {
		t.Fatalf("unexpected command response: %s", response.Body.String())
	}
}

func TestPasswordlessAccountLimitAndIssueTicket(t *testing.T) {
	var suffix [4]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	email := fmt.Sprintf("pl%x@example.invalid", suffix)
	t.Cleanup(func() {
		if err := model.DB.Where("user_email = ?", email).Delete(&model.Account{}).Error; err != nil {
			t.Errorf("delete test accounts: %v", err)
		}
	})

	var firstAccountID int
	for i := 0; i < model.MaxAccountsPerUser; i++ {
		body, _ := json.Marshal(map[string]any{
			"action": "CreateAccount",
			"in":     map[string]string{"user_email": email},
		})
		request := httptest.NewRequest(http.MethodPost, "/api/game/command", strings.NewReader(string(body)))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		HTTPHandle.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("create #%d status = %d, want 200; body = %s", i+1, response.Code, response.Body.String())
		}
		var result struct {
			Action string `json:"action"`
			Out    struct {
				ID        int    `json:"id"`
				Name      string `json:"name"`
				UserEmail string `json:"user_email"`
			} `json:"out"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Out.ID <= 0 || result.Out.Name == "" || result.Out.UserEmail != email {
			t.Fatalf("unexpected passwordless create output: %+v", result.Out)
		}
		if i == 0 {
			firstAccountID = result.Out.ID
		}
	}

	// 6th account must be rejected with 409 ACCOUNT_LIMIT_REACHED
	limitBody, _ := json.Marshal(map[string]any{
		"action": "CreateAccount",
		"in":     map[string]string{"user_email": email},
	})
	limitReq := httptest.NewRequest(http.MethodPost, "/api/game/command", strings.NewReader(string(limitBody)))
	limitReq.Header.Set("Content-Type", "application/json")
	limitResp := httptest.NewRecorder()
	HTTPHandle.ServeHTTP(limitResp, limitReq)
	if limitResp.Code != http.StatusConflict {
		t.Fatalf("6th create status = %d, want 409; body = %s", limitResp.Code, limitResp.Body.String())
	}

	// Wrong owner cannot issue login ticket
	wrongOwnerBody, _ := json.Marshal(map[string]any{
		"action": "IssueLoginTicket",
		"in":     map[string]any{"account_id": firstAccountID, "user_email": "other@example.invalid"},
	})
	wrongReq := httptest.NewRequest(http.MethodPost, "/api/game/command", strings.NewReader(string(wrongOwnerBody)))
	wrongReq.Header.Set("Content-Type", "application/json")
	wrongResp := httptest.NewRecorder()
	HTTPHandle.ServeHTTP(wrongResp, wrongReq)
	if wrongResp.Code != http.StatusForbidden {
		t.Fatalf("wrong owner ticket status = %d, want 403; body = %s", wrongResp.Code, wrongResp.Body.String())
	}

	// Owner can issue a single-use ticket
	ticketBody, _ := json.Marshal(map[string]any{
		"action": "IssueLoginTicket",
		"in":     map[string]any{"account_id": firstAccountID, "user_email": email},
	})
	ticketReq := httptest.NewRequest(http.MethodPost, "/api/game/command", strings.NewReader(string(ticketBody)))
	ticketReq.Header.Set("Content-Type", "application/json")
	ticketResp := httptest.NewRecorder()
	HTTPHandle.ServeHTTP(ticketResp, ticketReq)
	if ticketResp.Code != http.StatusOK {
		t.Fatalf("issue ticket status = %d, want 200; body = %s", ticketResp.Code, ticketResp.Body.String())
	}
	var ticketOut struct {
		Out model.MsgIssueLoginTicketReply `json:"out"`
	}
	if err := json.Unmarshal(ticketResp.Body.Bytes(), &ticketOut); err != nil {
		t.Fatal(err)
	}
	if ticketOut.Out.Ticket == "" || ticketOut.Out.AccountID != firstAccountID {
		t.Fatalf("unexpected ticket reply: %+v", ticketOut.Out)
	}
	if gotID, ok := ticket.Store.Consume(ticketOut.Out.Ticket); !ok || gotID != firstAccountID {
		t.Fatalf("Consume = (%d, %v), want (%d, true)", gotID, ok, firstAccountID)
	}
}
