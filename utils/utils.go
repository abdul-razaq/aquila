package utils

import (
	"flag"
	"fmt"
	"os"

	"github.com/abdul-razaq/aquila/config"
)

func ProcessFlags(cfg *config.Config) {
	flag.BoolVar(&cfg.AcceptedDisclaimer, "accept-disclaimer", false, "Accept the legal disclaimer")

	flag.StringVar(&cfg.TargetURL, "url", "", "The target URL to scan")
	flag.BoolVar(&cfg.VerbosityLevel.Quiet, "q", false, "Output only progress messages")
	flag.BoolVar(&cfg.VerbosityLevel.Quiet, "quiet", false, "Output only progress messages")

	flag.BoolVar(&cfg.VerbosityLevel.Silent, "s", false, "Output only progress and warning messages")
	flag.BoolVar(&cfg.VerbosityLevel.Silent, "silent", false, "Output only progress and warning messages")

	flag.BoolVar(&cfg.VerbosityLevel.Verbose, "v", false, "Output all information including progress, debug, error and warning messages")
	flag.BoolVar(&cfg.VerbosityLevel.Verbose, "verbose", false, "Output all information including progress, debug, error and warning messages")

	flag.BoolVar(&cfg.VerbosityLevel.Normal, "n", false, "Output progress and error messages")
	flag.BoolVar(&cfg.VerbosityLevel.Normal, "normal", false, "Output progress and error messages")

	flag.IntVar(&cfg.Depth, "d", 3, "On a scale of 1 to 5, how deep to scan the target URL")
	flag.IntVar(&cfg.Depth, "depth", 3, "On a scale of 1 to 5, how deep to scan the target URL")

	flag.Parse()

	ValidateVerbosityLevels(cfg)
}

func ValidateVerbosityLevels(cfg *config.Config) {
	levels := []bool{
		cfg.VerbosityLevel.Quiet,
		cfg.VerbosityLevel.Silent,
		cfg.VerbosityLevel.Verbose,
		cfg.VerbosityLevel.Normal,
	}

	count := 0

	for _, level := range levels {
		if level {
			count++
		}
	}

	if count > 1 {
		fmt.Fprintln(os.Stderr, "Please select only one verbosity level. Valid options are: (-q, -s, -v, -n)")
		flag.Usage()
		os.Exit(2)
	}
}
