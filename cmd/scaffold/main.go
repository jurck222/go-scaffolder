package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/jurck222/go-scaffolder/internal/config"
	"github.com/jurck222/go-scaffolder/internal/prompt"
	"github.com/jurck222/go-scaffolder/internal/runner"
	"github.com/jurck222/go-scaffolder/internal/scaffold"
)

func main() {
	templateFlag := flag.String("template", "", "override template repo URL")
	flag.Parse()

	cfg, err := config.Load(*templateFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	opts, err := prompt.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := scaffold.Run(cfg, opts, runner.ExecRunner{SSHKey: cfg.SSHKey}); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
