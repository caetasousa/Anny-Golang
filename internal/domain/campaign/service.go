package campaign

import (
	"anny/internal/contract"
	internalerrors "anny/internal/internalErrors"
)

type Service struct {
	Repository Repository
}

func (s *Service) Create(newCampaign contract.NewCampaignRequest) (string, error) {

	capaign, err := NewCampaign(newCampaign.Name, newCampaign.Content, newCampaign.Emails)
	if err != nil {
		return "", err
	}

	err = s.Repository.Save(capaign)
	if err != nil {
		return "", internalerrors.ErrInternal
	}

	return capaign.ID, nil
}
