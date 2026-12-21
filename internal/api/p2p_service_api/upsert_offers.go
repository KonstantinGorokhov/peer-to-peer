package p2p_service_api

import (
	"context"
	"log"

	"github.com/KonstantinGorokhov/peer-to-peer/internal/models"
	protomodels "github.com/KonstantinGorokhov/peer-to-peer/internal/pb/models"
	"github.com/KonstantinGorokhov/peer-to-peer/internal/pb/p2p_api"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"
)

func (api *P2PAPI) UpsertOffer(ctx context.Context, req *p2p_api.UpsertOfferRequest) (*p2p_api.UpsertOfferResponse, error) {
	log.Printf("Received request with offers: %d", len(req.Offers))

	offers, err := mapOffersByRequest(req.Offers)
	if err != nil {
		return &p2p_api.UpsertOfferResponse{}, err
	}

	err = api.service.UpsertOffer(ctx, offers)
	if err != nil {
		return &p2p_api.UpsertOfferResponse{}, err
	}

	return &p2p_api.UpsertOfferResponse{
		Offers: mapOffersByResponse(offers),
	}, nil
}

func mapOffersByRequest(offers []*protomodels.CreateOffer) ([]*models.Offer, error) {
	return lo.MapErr(offers, func(o *protomodels.CreateOffer, _ int) (*models.Offer, error) {
		sellerID, err := uuid.Parse(o.GetSellerId())
		if err != nil {
			return nil, err
		}

		price, err := decimal.NewFromString(o.GetPrice())
		if err != nil {
			return nil, err
		}

		amount, err := decimal.NewFromString(o.GetAvailableAmount())
		if err != nil {
			return nil, err
		}

		return &models.Offer{
			SellerID:        sellerID,
			Price:           price,
			AvailableAmount: amount,
		}, nil
	})
}
