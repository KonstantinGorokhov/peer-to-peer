package p2p_service_api

import (
	"context"
	"log"

	"github.com/KonstantinGorokhov/peer-to-peer/internal/models"
	protomodels "github.com/KonstantinGorokhov/peer-to-peer/internal/pb/models"
	"github.com/KonstantinGorokhov/peer-to-peer/internal/pb/p2p_api"
	"github.com/google/uuid"
	"github.com/samber/lo"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (api *P2PAPI) GetOffersByIDs(ctx context.Context, req *p2p_api.GetOffersByIDsRequest) (*p2p_api.GetOffersByIDsResponse, error) {
	log.Printf("Received request with IDs: %v", req.Ids)

	ids := make([]uuid.UUID, 0, len(req.Ids))
	for _, id := range req.Ids {
		parsedID, err := uuid.Parse(id)
		if err != nil {
			return &p2p_api.GetOffersByIDsResponse{}, err
		}
		ids = append(ids, parsedID)
	}

	response, err := api.service.GetOffersByIDs(ctx, ids)
	if err != nil {
		return &p2p_api.GetOffersByIDsResponse{}, err
	}

	return &p2p_api.GetOffersByIDsResponse{
		Offers: mapOffersByResponse(response),
	}, nil
}

func mapOffersByResponse(offers []*models.Offer) []*protomodels.Offer {
	return lo.Map(offers, func(o *models.Offer, _ int) *protomodels.Offer {
		return &protomodels.Offer{
			Id:              o.ID.String(),
			SellerId:        o.SellerID.String(),
			Price:           o.Price.String(),
			AvailableAmount: o.AvailableAmount.String(),
			CreatedAt:       timestamppb.New(o.CreatedAt),
		}
	})
}
