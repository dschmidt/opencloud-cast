package main

import (
	"os"

	"github.com/dschmidt/opencloud-cast/backend/pkg/command"
	"github.com/dschmidt/opencloud-cast/backend/pkg/config/defaults"
)

func main() {
	cfg := defaults.FullDefaultConfig()
	if err := command.Execute(cfg); err != nil {
		os.Exit(1)
	}
}
