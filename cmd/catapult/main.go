package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"git.kundeng.us/phoenix/catapult/internal/app"
	"git.kundeng.us/phoenix/catapult/internal/config"
	"git.kundeng.us/phoenix/catapult/internal/service/core"
	"git.kundeng.us/phoenix/catapult/internal/version"
)

func main() {
	log.Println(app.App_Name)

	versionFlag := config.CheckVersionFlag()
	if *versionFlag {
		fmt.Println(version.String())
		return
	}

	myApp, err := app.Load()
	if err != nil {
		log.Println("Error loading app: %w", err)
		return
	}

	service := core.NewService(myApp)
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	service.Start()

	<-sigChan
	service.Stop()
}
