package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"git.kundeng.us/phoenix/catapult/internal/config"
	"git.kundeng.us/phoenix/catapult/internal/version"
)

func main() {
	fmt.Println(config.App_Name)

	versionFlag := config.CheckVersionFlag()
	if *versionFlag {
		fmt.Println(version.String())
		return
	}

	service := config.NewService()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	service.Start()

	<-sigChan
	service.Stop()
}
