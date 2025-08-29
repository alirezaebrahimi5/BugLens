package main

import (
	"BugLens/internal/pkg/config"
	"flag"
	"log"
)

func main() {
	// get os path from params
	confPath := flag.String("config", "config.json", "path to config file")
	isProduction := flag.Bool("production", false, "enable production mode")
	flag.Parse()

	// Load the configs
	c, err := config.Load(*confPath)
	if err != nil {
		log.Panicf("Error loading config: %s", err)
	}

	// Start BugLens
	bugLens, err := NewBugLens(c, *isProduction)
	if err != nil {
		log.Panicf("Error initializing application: %s", err)
	}
	defer bugLens.Shutdown()

	err = bugLens.Run()
	if err != nil {
		log.Panicf("Error starting server: %s", err)
	}

}
