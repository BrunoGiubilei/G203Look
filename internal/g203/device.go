// Package g203 fala com o mouse Logitech G203 LIGHTSYNC via hidraw.
package g203

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	// VendorID e ProductID identificam o Logitech G203 LIGHTSYNC.
	VendorID  = "046d"
	ProductID = "c092"

	ledInterface = 1 // interface HID que aceita os comandos de LED
	ackTimeout   = 300 * time.Millisecond
)

var ifaceRe = regexp.MustCompile(`^\d+-[\d.]+:\d+\.(\d+)$`)

// ErrNotFound indica que o mouse não está conectado.
var ErrNotFound = errors.New("G203 LIGHTSYNC não encontrado; verifique se o mouse está conectado")

// FindHidraw localiza o /dev/hidraw da interface de LED do mouse.
func FindHidraw() (string, error) {
	matches, _ := filepath.Glob("/sys/class/hidraw/hidraw*")
	for _, syspath := range matches {
		real, err := filepath.EvalSymlinks(filepath.Join(syspath, "device"))
		if err != nil {
			continue
		}
		if !strings.Contains(strings.ToLower(real), VendorID+":"+ProductID) {
			continue
		}
		for _, part := range strings.Split(real, string(os.PathSeparator)) {
			if m := ifaceRe.FindStringSubmatch(part); m != nil {
				if n, _ := strconv.Atoi(m[1]); n == ledInterface {
					return "/dev/" + filepath.Base(syspath), nil
				}
			}
		}
	}
	return "", ErrNotFound
}

// Device é o hidraw aberto do mouse.
type Device struct {
	fd   int
	path string
	mu   sync.Mutex
}

// Open abre o hidraw da interface de LED.
func Open() (*Device, error) {
	path, err := FindHidraw()
	if err != nil {
		return nil, err
	}
	fd, err := syscall.Open(path, syscall.O_RDWR|syscall.O_NONBLOCK, 0)
	if err != nil {
		if errors.Is(err, syscall.EACCES) {
			return nil, fmt.Errorf("sem permissão para acessar %s (instale a regra udev)", path)
		}
		return nil, fmt.Errorf("abrindo %s: %w", path, err)
	}
	return &Device{fd: fd, path: path}, nil
}

// Path devolve o hidraw usado.
func (d *Device) Path() string { return d.path }

// Close fecha o dispositivo.
func (d *Device) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	return syscall.Close(d.fd)
}

func (d *Device) drain() {
	buf := make([]byte, 64)
	for {
		if _, err := syscall.Read(d.fd, buf); err != nil {
			return // EAGAIN: nada mais para ler
		}
	}
}

func (d *Device) waitAck() {
	buf := make([]byte, 64)
	deadline := time.Now().Add(ackTimeout)
	for time.Now().Before(deadline) {
		if _, err := syscall.Read(d.fd, buf); err == nil {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (d *Device) write(report []byte) error {
	if _, err := syscall.Write(d.fd, report); err != nil {
		return fmt.Errorf("enviando relatório: %w", err)
	}
	d.waitAck()
	return nil
}

// Send envia o comando ao mouse.
func (d *Device) Send(cmd Command) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.drain()
	if cmd.DisableOnboardMem {
		if err := d.write(hexBytes("10ff0e5b010305")); err != nil {
			return err
		}
	}
	if err := d.write(cmd.Report); err != nil {
		return err
	}
	if len(cmd.Report) >= 4 && cmd.Report[0] == 0x11 && cmd.Report[1] == 0xff &&
		cmd.Report[2] == 0x12 && cmd.Report[3] == 0x1b {
		return d.write(hexBytes("11ff127b00000000000000000000000000000000"))
	}
	return nil
}
