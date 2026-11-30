package main

import (
	"fmt"
	"restapi-watermark-remove/config"
	"restapi-watermark-remove/internal/app"
)

func main() {
	cfg, err := config.LoadConfig("./config/config.yaml")
	if err != nil {
		panic(fmt.Sprintf("error load config.yaml: %v", err))
	}

	app.Run(cfg)
}