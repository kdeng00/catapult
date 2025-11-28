package config

import (
	"flag"
)

func CheckVersionFlag() *bool {
	versionFlag := flag.Bool("version", false, "Print version information")
	flag.Parse()

	return versionFlag
}
