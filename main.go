package main

import (
	"clihttp/cmd"
	"os"
)

func main() {
	// Execute() é a função que dispara o CLI processado pelo Cobra
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}