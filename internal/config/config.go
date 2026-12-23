// Package config guarda a última configuração de LED e o autostart do g203-look.
package config

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"g203-look/internal/g203"
)

// LightingState é o estado da seção de iluminação da interface.
type LightingState struct {
	Effect     string    `json:"effect,omitempty"`
	Direction  string    `json:"direction,omitempty"`
	Colors     [3]string `json:"colors"`
	Rate       int       `json:"rate,omitempty"`
	Brightness int       `json:"brightness,omitempty"`
	Off        bool      `json:"off,omitempty"`
}

// Config é o conteúdo do arquivo de configuração.
type Config struct {
	LastLEDReport         string        `json:"last_led_report,omitempty"`
	LastLEDDisableOnboard bool          `json:"last_led_disable_onboard,omitempty"`
	Lighting              LightingState `json:"lighting"`
}

func configDir() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "g203-look"), nil
}

// Path devolve o caminho do arquivo de configuração.
func Path() (string, error) {
	d, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.json"), nil
}

// Load lê a configuração; devolve zero value se não existir.
func Load() Config {
	cfg := Config{}
	p, err := Path()
	if err != nil {
		return cfg
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, &cfg)
	return cfg
}

// Save grava a configuração.
func Save(cfg Config) error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

// LastCommand devolve o último comando de LED salvo.
func (c Config) LastCommand() (g203.Command, bool) {
	if c.LastLEDReport == "" {
		return g203.Command{}, false
	}
	report, err := hex.DecodeString(c.LastLEDReport)
	if err != nil || len(report) == 0 {
		return g203.Command{}, false
	}
	return g203.Command{Report: report, DisableOnboardMem: c.LastLEDDisableOnboard}, true
}

// SaveLastCommand registra o comando de LED para ser reaplicado no login.
func SaveLastCommand(cmd g203.Command) error {
	cfg := Load()
	cfg.LastLEDReport = hex.EncodeToString(cmd.Report)
	cfg.LastLEDDisableOnboard = cmd.DisableOnboardMem
	return Save(cfg)
}

// SaveLighting guarda o estado da interface de iluminação.
func SaveLighting(s LightingState) error {
	cfg := Load()
	cfg.Lighting = s
	return Save(cfg)
}

// AutostartPath devolve o caminho do .desktop de autostart.
func AutostartPath() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "autostart", "g203-ui.desktop"), nil
}

// AutostartEnabled informa se o autostart está ativo.
func AutostartEnabled() bool {
	p, err := AutostartPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(p)
	return err == nil
}

// EnableAutostart cria o .desktop que reaplica a última cor no login.
func EnableAutostart() error {
	p, err := AutostartPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		exe = "g203-ui"
	}
	entry := "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=G203 Look\n" +
		"Comment=Reaplica a última cor configurada no Logitech G203 LIGHTSYNC\n" +
		"Exec=" + exe + " --apply-last\n" +
		"Terminal=false\n" +
		"X-GNOME-Autostart-enabled=true\n"
	return os.WriteFile(p, []byte(entry), 0o644)
}

// DisableAutostart remove o .desktop de autostart.
func DisableAutostart() error {
	p, err := AutostartPath()
	if err != nil {
		return err
	}
	err = os.Remove(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
