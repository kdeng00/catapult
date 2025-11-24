package main

import (
	"flag"
	"fmt"

	"git.kundeng.us/phoenix/catapult/internal/version"
)

const App_Name = "catapult"

func main() {
	fmt.Println(App_Name)

	versionFlag := flag.Bool("version", false, "Print version information")
	flag.Parse()

	if *versionFlag {
		fmt.Println(version.String())
		return
	}
}
