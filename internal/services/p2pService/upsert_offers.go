package p2pService

import (
	"context"
	"time"

	"github.com/KonstantinGorokhov/peer-to-peer/internal/models"
	"github.com/google/uuid"
)

func (service *P2PService) UpsertOffer(ctx context.Context, offers []*models.Offer) error {

	for _, offer := range offers {
		offer.ID = uuid.New()
		offer.CreatedAt = time.Now().UTC()
	}

	return service.storage.UpsertOffer(ctx, offers)
}
