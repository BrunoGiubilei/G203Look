package g203

import (
	"encoding/hex"
	"testing"
)

func TestCommands(t *testing.T) {
	cases := []struct {
		name       string
		cmd        Command
		want       string
		onboardOff bool
	}{
		{"solid vermelho", Solid(Color{0xff, 0, 0}), "11ff0e1b0001ff00000000000000000001000000", true},
		{"solid apagado", Solid(Color{}), "11ff0e1b00010000000000000000000001000000", true},
		{"triple", Triple(Color{0xff, 0, 0}, Color{0, 0xff, 0}, Color{0, 0, 0xff}), "11ff121b01ff00000200ff00030000ff00000000", false},
		{"cycle", Cycle(10000, 100), "11ff0e1b00020000000000271064000001000000", true},
		{"breathe", Breathe(Color{0, 0xff, 0}, 10000, 100), "11ff0e1b000400ff002710006400000001000000", true},
		{"wave direita", Wave(10000, 100, false), "11ff0e1b00030000000000001001642701000000", true},
		{"wave esquerda", Wave(10000, 100, true), "11ff0e1b00030000000000001006642701000000", true},
		{"blend", Blend(10000, 100), "11ff0e1b00060000000000001027640001000000", true},
		{"intro on", Intro(true), "11ff0e3b01000101000000000000000000000000", false},
		{"intro off", Intro(false), "11ff0e3b01000102000000000000000000000000", false},
		{"dpi", DPI(800), "10ff0a3b000320", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hex.EncodeToString(tc.cmd.Report); got != tc.want {
				t.Errorf("report = %s, quer %s", got, tc.want)
			}
			if tc.cmd.DisableOnboardMem != tc.onboardOff {
				t.Errorf("DisableOnboardMem = %v, quer %v", tc.cmd.DisableOnboardMem, tc.onboardOff)
			}
		})
	}
}

func TestParseColor(t *testing.T) {
	cases := map[string]Color{
		"ff0000":  {0xff, 0, 0},
		"#00ff00": {0, 0xff, 0},
		"0000FF":  {0, 0, 0xff},
	}
	for in, want := range cases {
		got, ok := ParseColor(in)
		if !ok || got != want {
			t.Errorf("ParseColor(%q) = %v/%v, quer %v", in, got, ok, want)
		}
	}
	for _, bad := range []string{"", "fff", "gggggg", "ff00001"} {
		if _, ok := ParseColor(bad); ok {
			t.Errorf("ParseColor(%q) deveria falhar", bad)
		}
	}
}

func TestClamps(t *testing.T) {
	if got := rateHex(10); got != "03e8" {
		t.Errorf("rateHex(10) = %s, quer 03e8 (mínimo 1000)", got)
	}
	if got := brightnessHex(0); got != "01" {
		t.Errorf("brightnessHex(0) = %s, quer 01", got)
	}
	if got := brightnessHex(200); got != "64" {
		t.Errorf("brightnessHex(200) = %s, quer 64 (máximo 100)", got)
	}
	if got := hex.EncodeToString(DPI(10).Report); got != "10ff0a3b000032" {
		t.Errorf("DPI(10) = %s, quer 10ff0a3b000032 (mínimo 50)", got)
	}
}
