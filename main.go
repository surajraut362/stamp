package main

import (
	"flag"
	"fmt"
	"github.com/suraj/redis/config"
	"github.com/suraj/redis/server"
)

func setupFlags() {
	flag.StringVar(&config.Host, "host", config.Host, "host to listen on")
	flag.IntVar(&config.Port, "port", config.Port, "port to listen on")
	flag.Parse()
}

func main() {
	setupFlags()
	fmt.Println("Hello, Redis!")
	server.RunSyncTCPServer()
}
