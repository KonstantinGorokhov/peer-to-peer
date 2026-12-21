package bootstrap

import (
	"fmt"
	"log"

	"github.com/KonstantinGorokhov/peer-to-peer/config"
	"github.com/KonstantinGorokhov/peer-to-peer/internal/storage/wallet_pgstorage"
)

func InitWalletPGStorage(cfg *config.Config) *wallet_pgstorage.PGStorage {

	connectionString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.WalletDatabase.Username,
		cfg.WalletDatabase.Password,
		cfg.WalletDatabase.Host,
		cfg.WalletDatabase.Port,
		cfg.WalletDatabase.DBName,
		cfg.WalletDatabase.SSLMode)
	storage, err := wallet_pgstorage.NewPGStorage(connectionString)
	if err != nil {
		log.Panic(fmt.Sprintf("ошибка инициализации БД, %v", err))
	}
	return storage
}
