package p2pService

import (
	"context"

	"github.com/KonstantinGorokhov/peer-to-peer/internal/models"
	"github.com/google/uuid"
)

func (service *P2PService) GetOffersByIDs(ctx context.Context, ids []uuid.UUID) ([]*models.Offer, error) {
	return service.storage.GetOffersByIDs(ctx, ids)
}
