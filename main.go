package main

import (
	"github.com/abdul-razaq/aquila/config"
	"github.com/abdul-razaq/aquila/output"
	"github.com/abdul-razaq/aquila/utils"
)

func main() {
	cfg := config.Config{}

	utils.ProcessFlags(&cfg)

	output.PrintBanner(config.ProductName, config.ProductVersion)

	if !cfg.AcceptedDisclaimer {
		output.PrintDisclaimer()
		output.RequireUserAcceptance()
	}

	if cfg.TargetURL == "" {
		output.CollectURL(&cfg.TargetURL)
	}
}
