package player

import "testing"

func TestIsValidCharacterNameUTF8(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"a", true},
		{"剑", true},
		{"勇气骑士角色名称十字", true}, // 10 个 UTF-8 中文字符
		{"勇者★テスト漢字", true},   // 非 GBK / 混合 UTF-8 字符
		{"1234567890", true},
		{"", false},
		{"   ", false},
		{" 剑士", false},
		{"剑士 ", false},
		{"12345678901", false},
		{"十一字角色名称超过上限", false},
		{"bad\nname", false},
		{"bad\x7fname", false},
		{string([]byte{0xff, 0xfe}), false},
	}
	for _, tc := range tests {
		if got := isValidCharacterName(tc.name); got != tc.want {
			t.Errorf("isValidCharacterName(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}
