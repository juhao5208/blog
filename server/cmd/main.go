package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/juhao5208/blog/server/config"
)

func main() {
	fmt.Printf("======================== start blog server...")
	var configPath string
	flag.StringVar(&configPath, "config", "", "path to config file")
	flag.Parse()

	globalConfig, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatal("load config file error:", err)
	}

	fmt.Printf("log config: %+v\n", globalConfig.DB)
	fmt.Printf("server config: %+v\n", globalConfig.Server)
	fmt.Printf("db config: %+v\n", globalConfig.DB)

}
