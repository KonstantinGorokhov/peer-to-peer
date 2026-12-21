package p2pService

import (
	"context"

	"github.com/KonstantinGorokhov/peer-to-peer/internal/models"
	"github.com/google/uuid"
)

type P2PStorage interface {
	GetOffersByIDs(ctx context.Context, ids []uuid.UUID) ([]*models.Offer, error)
	UpsertOffer(ctx context.Context, offers []*models.Offer) error
}
type P2PService struct {
	storage P2PStorage
}

func NewP2PService(storage P2PStorage) *P2PService {
	return &P2PService{
		storage: storage,
	}
}
