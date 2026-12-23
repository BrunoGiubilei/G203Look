// Package ui implementa a janela GTK do g203-look.
package ui

import (
	"math"

	"github.com/gotk3/gotk3/gdk"
	"github.com/gotk3/gotk3/glib"
	"github.com/gotk3/gotk3/gtk"

	"g203-look/internal/config"
	"g203-look/internal/g203"
)

const debounceMs = 300

// App guarda o estado da janela.
type App struct {
	win *gtk.Window

	dev *g203.Device

	deviceLabel *gtk.Label
	statusLabel *gtk.Label

	effect    *gtk.ComboBoxText
	direction *gtk.ComboBoxText
	colors    [3]*gtk.ColorButton
	rate      *gtk.Scale
	bright    *gtk.Scale
	off       *gtk.Switch
	dpi       *gtk.SpinButton
	intro     *gtk.Switch
	autostart *gtk.Switch

	pendingApply glib.SourceHandle
	pendingDPI   glib.SourceHandle
}

// Run abre a interface e entra no loop principal do GTK.
func Run() {
	gtk.Init(nil)

	app := &App{}
	app.build()
	app.restoreSaved()
	app.connect()
	app.refreshDevice()
	app.updateSensitivity()

	app.win.ShowAll()
	gtk.Main()
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func (a *App) build() {
	win, err := gtk.WindowNew(gtk.WINDOW_TOPLEVEL)
	must(err)
	a.win = win
	win.SetTitle("G203 Look")
	win.SetDefaultSize(460, 600)
	win.Connect("destroy", func() {
		if a.dev != nil {
			a.dev.Close()
		}
		gtk.MainQuit()
	})

	header, err := gtk.HeaderBarNew()
	must(err)
	header.SetTitle("G203 LIGHTSYNC")
	header.SetSubtitle("Logitech G203 Lightsync")
	header.SetShowCloseButton(true)
	win.SetTitlebar(header)

	mainBox, err := gtk.BoxNew(gtk.ORIENTATION_VERTICAL, 12)
	must(err)
	mainBox.SetMarginStart(12)
	mainBox.SetMarginEnd(12)
	mainBox.SetMarginTop(12)
	mainBox.SetMarginBottom(12)
	win.Add(mainBox)

	deviceBox, err := gtk.BoxNew(gtk.ORIENTATION_HORIZONTAL, 8)
	must(err)
	a.deviceLabel, err = gtk.LabelNew("Mouse: procurando…")
	must(err)
	a.deviceLabel.SetXAlign(0)
	reload, err := gtk.ButtonNewWithLabel("Recarregar")
	must(err)
	reload.Connect("clicked", func() { a.refreshDevice() })
	deviceBox.PackStart(a.deviceLabel, true, true, 0)
	deviceBox.PackEnd(reload, false, false, 0)
	mainBox.PackStart(deviceBox, false, false, 0)

	mainBox.PackStart(a.buildLighting(), false, false, 0)
	mainBox.PackStart(a.buildSensor(), false, false, 0)

	a.statusLabel, err = gtk.LabelNew("")
	must(err)
	a.statusLabel.SetXAlign(0)
	a.statusLabel.SetLineWrap(true)
	mainBox.PackEnd(a.statusLabel, false, false, 0)
}

func (a *App) buildLighting() *gtk.Frame {
	frame, err := gtk.FrameNew("Iluminação")
	must(err)
	grid, err := gtk.GridNew()
	must(err)
	grid.SetBorderWidth(10)
	grid.SetRowSpacing(8)
	grid.SetColumnSpacing(12)
	frame.Add(grid)

	row := 0
	addRow := func(label string, w gtk.IWidget) {
		l, err := gtk.LabelNew(label)
		must(err)
		l.SetHAlign(gtk.ALIGN_START)
		grid.Attach(l, 0, row, 1, 1)
		grid.Attach(w, 1, row, 1, 1)
		row++
	}

	a.effect, err = gtk.ComboBoxTextNew()
	must(err)
	a.effect.Append("solid", "Cor fixa")
	a.effect.Append("triple", "Três zonas")
	a.effect.Append("cycle", "Ciclo de cores")
	a.effect.Append("breathe", "Respiração")
	a.effect.Append("wave", "Onda")
	a.effect.Append("blend", "Mistura")
	a.effect.SetActiveID("solid")
	addRow("Efeito", a.effect)

	names := [3]string{"Zona esquerda", "Zona central", "Zona direita"}
	defaults := [3]*gdk.RGBA{
		gdk.NewRGBA(1, 0, 0, 1),
		gdk.NewRGBA(0, 1, 0, 1),
		gdk.NewRGBA(0, 0, 1, 1),
	}
	for i := range a.colors {
		btn, err := gtk.ColorButtonNew()
		must(err)
		btn.SetRGBA(defaults[i])
		a.colors[i] = btn
		addRow(names[i], btn)
	}

	a.direction, err = gtk.ComboBoxTextNew()
	must(err)
	a.direction.Append("right", "Direita")
	a.direction.Append("left", "Esquerda")
	a.direction.SetActiveID("right")
	addRow("Direção (onda)", a.direction)

	a.rate, err = gtk.ScaleNewWithRange(gtk.ORIENTATION_HORIZONTAL, 1000, 60000, 500)
	must(err)
	a.rate.SetValue(10000)
	a.rate.SetDrawValue(true)
	a.rate.SetHExpand(true)
	addRow("Velocidade (ms)", a.rate)

	a.bright, err = gtk.ScaleNewWithRange(gtk.ORIENTATION_HORIZONTAL, 1, 100, 1)
	must(err)
	a.bright.SetValue(100)
	a.bright.SetDrawValue(true)
	a.bright.SetHExpand(true)
	addRow("Brilho (%)", a.bright)

	a.off, err = gtk.SwitchNew()
	must(err)
	addRow("Desligar LEDs", a.off)

	return frame
}

func (a *App) buildSensor() *gtk.Frame {
	frame, err := gtk.FrameNew("Sensor e extras")
	must(err)
	grid, err := gtk.GridNew()
	must(err)
	grid.SetBorderWidth(10)
	grid.SetRowSpacing(8)
	grid.SetColumnSpacing(12)
	frame.Add(grid)

	row := 0
	addRow := func(label string, w gtk.IWidget) {
		l, err := gtk.LabelNew(label)
		must(err)
		l.SetHAlign(gtk.ALIGN_START)
		grid.Attach(l, 0, row, 1, 1)
		grid.Attach(w, 1, row, 1, 1)
		row++
	}

	a.dpi, err = gtk.SpinButtonNewWithRange(50, 8000, 50)
	must(err)
	a.dpi.SetValue(800)
	addRow("DPI", a.dpi)

	a.intro, err = gtk.SwitchNew()
	must(err)
	addRow("Efeito de inicialização", a.intro)

	a.autostart, err = gtk.SwitchNew()
	must(err)
	a.autostart.SetActive(config.AutostartEnabled())
	addRow("Iniciar junto com a sessão", a.autostart)

	return frame
}

// restoreSaved recarrega nos controles o último estado de iluminação salvo.
// Deve rodar antes de connect para não disparar envios ao mouse.
func (a *App) restoreSaved() {
	s := config.Load().Lighting
	if s.Effect != "" {
		a.effect.SetActiveID(s.Effect)
	}
	if s.Direction != "" {
		a.direction.SetActiveID(s.Direction)
	}
	for i, hexColor := range s.Colors {
		if c, ok := g203.ParseColor(hexColor); ok {
			a.colors[i].SetRGBA(gdk.NewRGBA(
				float64(c.R)/255, float64(c.G)/255, float64(c.B)/255, 1))
		}
	}
	if s.Rate > 0 {
		a.rate.SetValue(float64(s.Rate))
	}
	if s.Brightness > 0 {
		a.bright.SetValue(float64(s.Brightness))
	}
	a.off.SetActive(s.Off)
}

// lightingState fotografa o estado atual dos controles de iluminação.
func (a *App) lightingState() config.LightingState {
	var colors [3]string
	for i := range a.colors {
		colors[i] = a.color(i).Hex()
	}
	return config.LightingState{
		Effect:     activeID(a.effect),
		Direction:  activeID(a.direction),
		Colors:     colors,
		Rate:       a.rateValue(),
		Brightness: a.brightValue(),
		Off:        a.off.GetActive(),
	}
}

func (a *App) connect() {
	a.effect.Connect("changed", func() {
		a.updateSensitivity()
		a.scheduleApply()
	})
	a.direction.Connect("changed", func() { a.scheduleApply() })
	for i := range a.colors {
		a.colors[i].Connect("color-set", func() { a.scheduleApply() })
	}
	a.rate.Connect("value-changed", func() { a.scheduleApply() })
	a.bright.Connect("value-changed", func() { a.scheduleApply() })
	a.off.Connect("notify::active", func() {
		a.updateSensitivity()
		a.scheduleApply()
	})
	a.dpi.Connect("value-changed", func() { a.scheduleDPI() })
	a.intro.Connect("notify::active", func() {
		a.send(g203.Intro(a.intro.GetActive()), "Inicialização atualizada ✓", false)
	})
	a.autostart.Connect("notify::active", func() {
		var err error
		if a.autostart.GetActive() {
			err = config.EnableAutostart()
		} else {
			err = config.DisableAutostart()
		}
		if err != nil {
			a.setStatus("Erro no autostart: " + err.Error())
			return
		}
		if a.autostart.GetActive() {
			a.setStatus("Autostart ativado: a última cor será reaplicada no login ✓")
		} else {
			a.setStatus("Autostart desativado")
		}
	})
}

func (a *App) refreshDevice() {
	if a.dev != nil {
		a.dev.Close()
		a.dev = nil
	}
	dev, err := g203.Open()
	if err != nil {
		a.deviceLabel.SetText("Mouse: não encontrado")
		a.setStatus(err.Error())
		return
	}
	a.dev = dev
	a.deviceLabel.SetText("Mouse: " + dev.Path())
	a.setStatus("Pronto")
}

func (a *App) setStatus(msg string) {
	a.statusLabel.SetText(msg)
}

func (a *App) scheduleApply() {
	if a.pendingApply != 0 {
		glib.SourceRemove(a.pendingApply)
	}
	a.pendingApply = glib.TimeoutAdd(debounceMs, func() bool {
		a.pendingApply = 0
		a.applyLighting()
		return false
	})
}

func (a *App) scheduleDPI() {
	if a.pendingDPI != 0 {
		glib.SourceRemove(a.pendingDPI)
	}
	a.pendingDPI = glib.TimeoutAdd(debounceMs, func() bool {
		a.pendingDPI = 0
		a.send(g203.DPI(int(a.dpi.GetValue())), "DPI ajustado ✓", false)
		return false
	})
}

func (a *App) applyLighting() {
	cmd, ok := a.lightingCommand()
	if !ok {
		return
	}
	a.send(cmd, "Aplicado ✓", true)
}

func (a *App) send(cmd g203.Command, okMsg string, persist bool) {
	if a.dev == nil {
		a.setStatus("Mouse não encontrado")
		return
	}
	dev := a.dev
	a.setStatus("Enviando…")
	go func() {
		err := dev.Send(cmd)
		glib.IdleAdd(func() bool {
			if err != nil {
				a.setStatus("Erro: " + err.Error())
			} else {
				if persist {
					_ = config.SaveLastCommand(cmd)
					_ = config.SaveLighting(a.lightingState())
				}
				a.setStatus(okMsg)
			}
			return false
		})
	}()
}

func (a *App) lightingCommand() (g203.Command, bool) {
	if a.off.GetActive() {
		return g203.Solid(g203.Color{}), true
	}
	switch activeID(a.effect) {
	case "solid":
		return g203.Solid(a.color(0)), true
	case "triple":
		return g203.Triple(a.color(0), a.color(1), a.color(2)), true
	case "cycle":
		return g203.Cycle(a.rateValue(), a.brightValue()), true
	case "breathe":
		return g203.Breathe(a.color(0), a.rateValue(), a.brightValue()), true
	case "wave":
		return g203.Wave(a.rateValue(), a.brightValue(), activeID(a.direction) == "left"), true
	case "blend":
		return g203.Blend(a.rateValue(), a.brightValue()), true
	}
	return g203.Command{}, false
}

func (a *App) updateSensitivity() {
	off := a.off.GetActive()
	id := activeID(a.effect)

	enable := func(w interface{ SetSensitive(bool) }, on bool) {
		w.SetSensitive(!off && on)
	}

	enable(a.effect, true)
	enable(a.colors[0], id == "solid" || id == "breathe" || id == "triple")
	enable(a.colors[1], id == "triple")
	enable(a.colors[2], id == "triple")
	enable(a.direction, id == "wave")
	enable(a.rate, id == "cycle" || id == "breathe" || id == "wave" || id == "blend")
	enable(a.bright, id == "cycle" || id == "breathe" || id == "wave" || id == "blend")
}

func (a *App) color(i int) g203.Color {
	rgba := a.colors[i].GetRGBA()
	return g203.Color{
		R: uint8(math.Round(rgba.GetRed() * 255)),
		G: uint8(math.Round(rgba.GetGreen() * 255)),
		B: uint8(math.Round(rgba.GetBlue() * 255)),
	}
}

func (a *App) rateValue() int   { return int(a.rate.GetValue()) }
func (a *App) brightValue() int { return int(a.bright.GetValue()) }

func activeID(c *gtk.ComboBoxText) string {
	return c.GetActiveID()
}
