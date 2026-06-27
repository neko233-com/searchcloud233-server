package main

import (
	"flag"
	"log"

	"searchcloud233-server/internal/config"
	"searchcloud233-server/internal/server"
)

func main() {
	cfgPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		cfg = config.Default()
		log.Printf("using default config: %v", err)
	}

	server.Run(cfg)
}
