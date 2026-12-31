package console

import "testing"

func TestDecodeSecretToken(t *testing.T) {
	// Captured at 00443BF0 by game_exe_console_token.py.
	for _, tc := range []struct{ input, want string }{
		{"", ""}, {"a", "0"}, {"racoiaws", "0YAKikQs"}, {"a b", "0V8"}, {"1test", "0rEWQ"},
		{"ABC", "038"}, {"abcdefg", "0ZAnS9s"}, {"한글", "0R"}, {"한ab", "0Y8"}, {"a한b", "0x8"},
		{"a😀b", "0qGh"}, {"é😀한!", "0qGr4"}, {"abc\x00def", "0ZA"}, {"\x00tail", ""},
		{"a\x00b", "0"}, {"a\u0001z", "00u"},
	} {
		if got := EncodeSecret(tc.input); got != tc.want {
			t.Errorf("EncodeSecret(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
