package p2pService

import (
	"errors"

	"github.com/KonstantinGorokhov/peer-to-peer/internal/models"
	"github.com/google/uuid"
)

func (s *P2PServiceSuite) TestGetOffersByIDsSuccess() {
	ids := []uuid.UUID{uuid.New(), uuid.New()}

	want := []*models.Offer{
		{ID: ids[0]},
		{ID: ids[1]},
	}

	s.storage.EXPECT().
		GetOffersByIDs(s.ctx, ids).
		Return(want, nil).
		Once()

	got, err := s.service.GetOffersByIDs(s.ctx, ids)

	s.Require().NoError(err)
	s.Equal(want, got)
}

func (s *P2PServiceSuite) TestGetOffersByIDsNotFound() {
	ids := []uuid.UUID{uuid.New()}

	s.storage.EXPECT().
		GetOffersByIDs(s.ctx, ids).
		Return(nil, nil).
		Once()

	got, err := s.service.GetOffersByIDs(s.ctx, ids)

	s.Require().NoError(err)
	s.Nil(got)
}

func (s *P2PServiceSuite) TestGetOffersByIDsStorageError() {
	ids := []uuid.UUID{uuid.New()}
	wantErr := errors.New("storage unavailable")

	s.storage.EXPECT().
		GetOffersByIDs(s.ctx, ids).
		Return(nil, wantErr).
		Once()

	got, err := s.service.GetOffersByIDs(s.ctx, ids)

	s.Require().ErrorIs(err, wantErr)
	s.Nil(got)
}
