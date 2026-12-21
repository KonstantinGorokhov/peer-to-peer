package p2pService

import (
	"context"
	"testing"

	"github.com/KonstantinGorokhov/peer-to-peer/internal/services/p2pService/mocks"
	"github.com/stretchr/testify/suite"
)

type P2PServiceSuite struct {
	suite.Suite

	ctx     context.Context
	storage *mocks.MockP2PStorage
	service *P2PService
}

func TestP2PServiceSuite(t *testing.T) {
	suite.Run(t, new(P2PServiceSuite))
}

func (s *P2PServiceSuite) SetupTest() {
	s.ctx = context.Background()
	s.storage = mocks.NewMockP2PStorage(s.T())
	s.service = NewP2PService(s.storage)
}
