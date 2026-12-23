package g203

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// Color é uma cor RGB.
type Color struct {
	R, G, B uint8
}

// Hex devolve a cor como "rrggbb".
func (c Color) Hex() string { return fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B) }

// ParseColor interpreta "rrggbb" (com ou sem '#').
func ParseColor(s string) (Color, bool) {
	s = strings.TrimPrefix(strings.ToLower(s), "#")
	if len(s) != 6 {
		return Color{}, false
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return Color{}, false
	}
	return Color{R: b[0], G: b[1], B: b[2]}, true
}

// Command é um relatório HID pronto para envio ao mouse.
type Command struct {
	Report []byte
	// DisableOnboardMem desativa temporariamente a memória onboard antes
	// do comando; necessário para os efeitos de LED deste modelo.
	DisableOnboardMem bool
}

func hexBytes(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err) // as strings usadas aqui são constantes internas válidas
	}
	return b
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// rateHex formata a velocidade (ms) como 4 dígitos hex.
func rateHex(rate int) string { return fmt.Sprintf("%04x", clamp(rate, 1000, 65535)) }

// brightnessHex formata o brilho (%) como 2 dígitos hex.
func brightnessHex(b int) string { return fmt.Sprintf("%02x", clamp(b, 1, 100)) }

// Solid deixa as 3 zonas na mesma cor.
func Solid(c Color) Command {
	return Command{
		Report:            hexBytes("11ff0e1b0001" + c.Hex() + "000000000000" + "0001000000"),
		DisableOnboardMem: true,
	}
}

// Triple define uma cor por zona (esquerda, central, direita).
func Triple(left, center, right Color) Command {
	return Command{
		Report: hexBytes("11ff121b01" + left.Hex() + "02" + center.Hex() + "03" + right.Hex() + "00000000"),
	}
}

// Cycle percorre todas as cores.
func Cycle(rate, brightness int) Command {
	return Command{
		Report:            hexBytes("11ff0e1b0002" + "0000000000" + rateHex(rate) + brightnessHex(brightness) + "000001000000"),
		DisableOnboardMem: true,
	}
}

// Breathe faz uma respiração em uma cor.
func Breathe(c Color, rate, brightness int) Command {
	return Command{
		Report:            hexBytes("11ff0e1b0004" + c.Hex() + rateHex(rate) + "00" + brightnessHex(brightness) + "00000001000000"),
		DisableOnboardMem: true,
	}
}

// Wave é como o ciclo, mas com aparência de movimento.
func Wave(rate, brightness int, left bool) Command {
	r := rateHex(rate)
	state := "01"
	if left {
		state = "06"
	}
	return Command{
		Report:            hexBytes("11ff0e1b0003" + "000000000000" + r[2:4] + state + brightnessHex(brightness) + r[0:2] + "01000000"),
		DisableOnboardMem: true,
	}
}

// Blend mistura as cores laterais com atraso.
func Blend(rate, brightness int) Command {
	r := rateHex(rate)
	return Command{
		Report:            hexBytes("11ff0e1b0006" + "000000000000" + r[2:4] + r[0:2] + brightnessHex(brightness) + "0001000000"),
		DisableOnboardMem: true,
	}
}

// Intro liga ou desliga o efeito de inicialização.
func Intro(on bool) Command {
	toggle := "02"
	if on {
		toggle = "01"
	}
	return Command{Report: hexBytes("11ff0e3b010001" + toggle + "000000000000000000000000")}
}

// DPI ajusta a sensibilidade do sensor (50–8000).
func DPI(value int) Command {
	return Command{Report: hexBytes("10ff0a3b00" + fmt.Sprintf("%04x", clamp(value, 50, 8000)))}
}
