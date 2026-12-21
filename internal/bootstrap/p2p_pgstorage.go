package bootstrap

import (
	"fmt"
	"log"

	"github.com/KonstantinGorokhov/peer-to-peer/config"
	"github.com/KonstantinGorokhov/peer-to-peer/internal/storage/p2p_pgstorage"
)

func InitP2PPGStorage(cfg *config.Config) *p2p_pgstorage.PGStorage {

	connectionString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.P2PDatabase.Username,
		cfg.P2PDatabase.Password,
		cfg.P2PDatabase.Host,
		cfg.P2PDatabase.Port,
		cfg.P2PDatabase.DBName,
		cfg.P2PDatabase.SSLMode)
	storage, err := p2p_pgstorage.NewPGStorage(connectionString)
	if err != nil {
		log.Panic(fmt.Sprintf("ошибка инициализации БД, %v", err))
	}
	return storage
}
