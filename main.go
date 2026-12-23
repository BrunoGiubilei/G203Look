package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"g203-look/internal/config"
	"g203-look/internal/g203"
	"g203-look/internal/ui"
)

func main() {
	applyLast := flag.Bool("apply-last", false,
		"aplica a última configuração de LED salva e sai (usado pelo autostart)")
	flag.Parse()

	if *applyLast {
		if err := applyLastCommand(); err != nil {
			fmt.Fprintln(os.Stderr, "g203-ui:", err)
			os.Exit(1)
		}
		return
	}

	ui.Run()
}

func applyLastCommand() error {
	cmd, ok := config.Load().LastCommand()
	if !ok {
		return nil // nada salvo ainda: nada a fazer
	}
	dev, err := g203.Open()
	if err != nil {
		if errors.Is(err, g203.ErrNotFound) {
			return nil // mouse desconectado no login: ignora em silêncio
		}
		return err
	}
	defer dev.Close()
	return dev.Send(cmd)
}
