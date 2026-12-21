package main

import (
	"fmt"
	"os"

	"github.com/KonstantinGorokhov/peer-to-peer/config"
	"github.com/KonstantinGorokhov/peer-to-peer/internal/api/p2p_service_api"
	"github.com/KonstantinGorokhov/peer-to-peer/internal/bootstrap"
	"github.com/KonstantinGorokhov/peer-to-peer/internal/services/p2pService"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}

	storage := bootstrap.InitP2PPGStorage(cfg)
	service := p2pService.NewP2PService(storage)
	api := p2p_service_api.NewP2PAPI(service)

	bootstrap.AppRun(api)
}
