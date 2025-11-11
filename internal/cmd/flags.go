package cmd

import (
	"flag"
	"fmt"
	"os"
)

var version = "dev" // This will be overwritten by ldflags

type Flags struct {
	Dangerous bool
	Debug     bool
	Config    string
	Version   bool
}

func ParseFlags() *Flags {
	flags := &Flags{}

	flag.BoolVar(&flags.Dangerous, "dangerous", false, "Enable dangerous commands")
	flag.BoolVar(&flags.Debug, "debug", false, "Enable debug logging")
	flag.StringVar(&flags.Config, "config", "", "Path to config file")
	flag.BoolVar(&flags.Version, "version", false, "Print version and exit")

	flag.Parse()

	if flags.Version {
		fmt.Println(version)
		os.Exit(0)
	}

	return flags
}
