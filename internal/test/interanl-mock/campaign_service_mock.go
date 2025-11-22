package internalMocks

import (
	"anny/internal/contract"

	"github.com/stretchr/testify/mock"
)

type CampaignServiceMock struct {
	mock.Mock
}

func (r *CampaignServiceMock) Create(newCampaign contract.NewCampaignRequest) (string, error) {
	args := r.Called(newCampaign)
	return args.String(0), args.Error(1)
}

func (r *CampaignServiceMock) GetBy(id string) (*contract.CampaignResponse, error) {
	//args := r.Called(id)
	return nil, nil
}

func (r *CampaignServiceMock) Delete(id string) error {
	return nil
}
