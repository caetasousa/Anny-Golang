package endpoints

import (
	"net/http"

)

func (h *Handler) CampaignGet(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
	
	camaigns, err := h.CampaignService.Repository.Get()
	return camaigns, 200, err
}