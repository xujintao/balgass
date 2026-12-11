package utils

import "testing"

func TestValidAddress(t *testing.T) {
	for _, address := range []string{"127.0.0.1", "255.255.255.255", "game.r2f2.com", "a-b.example"} {
		if !ValidAddress(address) {
			t.Errorf("rejected %q", address)
		}
	}
	for _, address := range []string{"", "game.example.com", "https://game", "game:56900", "bad..host", "-bad.example", "game/host", "::1", "999.999.999.999"} {
		if ValidAddress(address) {
			t.Errorf("accepted %q", address)
		}
	}
}

func TestValidHTTPURL(t *testing.T) {
	for _, raw := range []string{
		"http://localhost:8081",
		"http://127.0.0.1:8081",
		"https://game.r2f2.com",
		"https://game.r2f2.com/s1",
		"https://s1.game.r2f2.com",
	} {
		if !ValidHTTPURL(raw) {
			t.Errorf("rejected %q", raw)
		}
	}
	longURL := "https://game.r2f2.com/" + string(make([]byte, 120))
	for _, raw := range []string{
		"",
		"ws://localhost:8081/api/game",
		"wss://game.r2f2.com/api/game",
		"http://localhost:8081/",
		"https://game.r2f2.com/s1/",
		"https://user:pass@game.r2f2.com",
		"https://game.r2f2.com?foo=bar",
		"https://game.r2f2.com#frag",
		"https://game.r2f2.com/s1?",
		"https://",
		"http://localhost:8081/with space",
		longURL,
	} {
		if ValidHTTPURL(raw) {
			t.Errorf("accepted %q", raw)
		}
	}
}
