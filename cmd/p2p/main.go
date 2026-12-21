package main

import (
	"fmt"
	"os"

	"github.com/KonstantinGorokhov/peer-to-peer/config"
	"github.com/KonstantinGorokhov/peer-to-peer/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	// p2pStorage := bootstrap.InitP2PPGStorage(cfg)
	bootstrap.InitP2PPGStorage(cfg)
}
