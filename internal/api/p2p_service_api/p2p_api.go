package p2p_service_api

import (
	"context"

	"github.com/KonstantinGorokhov/peer-to-peer/internal/models"
	"github.com/KonstantinGorokhov/peer-to-peer/internal/pb/p2p_api"
	"github.com/google/uuid"
)

type P2PService interface {
	GetOffersByIDs(ctx context.Context, ids []uuid.UUID) ([]*models.Offer, error)
	UpsertOffer(ctx context.Context, offers []*models.Offer) error
}

type P2PAPI struct {
	p2p_api.UnimplementedP2PServiceServer

	service P2PService
}

func NewP2PAPI(service P2PService) *P2PAPI {
	return &P2PAPI{
		service: service,
	}
}
