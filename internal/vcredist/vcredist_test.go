package vcredist

import (
	"net/url"
	"testing"
)

func TestSufficient(t *testing.T) {
	for v, want := range map[Version]bool{
		{14, 29, 30133}: false,
		{14, 38, 33135}: false,
		{14, 40, 33810}: true,
		{14, 44, 35211}: true,
		{15, 0, 0}:      true,
	} {
		if got := v.Sufficient(); got != want {
			t.Errorf("%s: got %v", v, got)
		}
	}
}

func TestMicrosoftHost(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://aka.ms/vc14/vc_redist.x64.exe":                       true,
		"https://download.visualstudio.microsoft.com/download/pr/x/y": true,
		"http://download.visualstudio.microsoft.com/x":                false,
		"https://microsoft.com.evil.example/x":                        false,
		"https://evilmicrosoft.com/x":                                 false,
	} {
		u, _ := url.Parse(raw)
		if got := microsoftHost(u); got != want {
			t.Errorf("%s: got %v", raw, got)
		}
	}
}

func TestSucceeded(t *testing.T) {
	for code, want := range map[int]bool{0: true, 3010: true, 1638: true, 1602: false, 1: false} {
		if Succeeded(code) != want {
			t.Errorf("exit code %d", code)
		}
	}
}
