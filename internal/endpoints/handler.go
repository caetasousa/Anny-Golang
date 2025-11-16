package endpoints

import "anny/internal/domain/campaign"

type Handler struct {
	CampaignService campaign.Service
}