package config

import (
	"testing"

	"g203-look/internal/g203"
)

func TestLastCommandRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cmd := g203.Solid(g203.Color{R: 0xff})
	if err := SaveLastCommand(cmd); err != nil {
		t.Fatal(err)
	}

	got, ok := Load().LastCommand()
	if !ok {
		t.Fatal("nenhum comando salvo")
	}
	if string(got.Report) != string(cmd.Report) || got.DisableOnboardMem != cmd.DisableOnboardMem {
		t.Errorf("comando = %x/%v, quer %x/%v",
			got.Report, got.DisableOnboardMem, cmd.Report, cmd.DisableOnboardMem)
	}
}

func TestLightingRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	want := LightingState{
		Effect:     "wave",
		Direction:  "left",
		Colors:     [3]string{"ff0000", "00ff00", "0000ff"},
		Rate:       5000,
		Brightness: 80,
	}
	if err := SaveLighting(want); err != nil {
		t.Fatal(err)
	}
	// salvar um comando de LED não pode apagar o estado da interface
	if err := SaveLastCommand(g203.Solid(g203.Color{})); err != nil {
		t.Fatal(err)
	}
	if got := Load().Lighting; got != want {
		t.Errorf("Lighting = %+v, quer %+v", got, want)
	}
}

func TestAutostart(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	if AutostartEnabled() {
		t.Fatal("autostart não deveria estar ativo")
	}
	if err := EnableAutostart(); err != nil {
		t.Fatal(err)
	}
	if !AutostartEnabled() {
		t.Fatal("autostart deveria estar ativo")
	}
	if err := DisableAutostart(); err != nil {
		t.Fatal(err)
	}
	if AutostartEnabled() {
		t.Fatal("autostart deveria estar desativado")
	}
}
