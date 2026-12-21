package p2pService

import (
	"errors"
	"time"

	"github.com/KonstantinGorokhov/peer-to-peer/internal/models"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/mock"
)

func (s *P2PServiceSuite) TestUpsertOfferSuccess() {
	sellerID := uuid.New()
	price := decimal.NewFromInt(95)
	amount := decimal.NewFromInt(100)

	offers := []*models.Offer{
		{
			SellerID:        sellerID,
			Price:           price,
			AvailableAmount: amount,
		},
		{
			SellerID:        sellerID,
			Price:           price,
			AvailableAmount: amount,
		},
	}

	started := time.Now().UTC()

	s.storage.EXPECT().
		UpsertOffer(s.ctx, mock.MatchedBy(func(got []*models.Offer) bool {
			if len(got) != 2 || got[0] == nil || got[1] == nil {
				return false
			}

			for _, offer := range got {
				if offer.ID == uuid.Nil ||
					offer.CreatedAt.Before(started) ||
					offer.CreatedAt.After(time.Now().UTC()) ||
					offer.SellerID != sellerID ||
					!offer.Price.Equal(price) ||
					!offer.AvailableAmount.Equal(amount) {
					return false
				}
			}

			return got[0].ID != got[1].ID
		})).
		Return(nil).
		Once()

	err := s.service.UpsertOffer(s.ctx, offers)

	s.Require().NoError(err)
}

func (s *P2PServiceSuite) TestUpsertOfferStorageError() {
	offers := []*models.Offer{
		{SellerID: uuid.New()},
	}

	wantErr := errors.New("storage unavailable")

	s.storage.EXPECT().
		UpsertOffer(s.ctx, mock.Anything).
		Return(wantErr).
		Once()

	err := s.service.UpsertOffer(s.ctx, offers)

	s.Require().ErrorIs(err, wantErr)
}
