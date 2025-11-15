package main

import (
	"anny/internal/domain/campaign"

	"github.com/go-playground/validator/v10"
)

func main() {
	campaign := campaign.Campaign{}
	validate := validator.New()
	err := validate.Struct(campaign)
	if err == nil {
		println("Nenhum erro de validação encontrado")
	} else {
		validationErrors := err.(validator.ValidationErrors)
		for _, v := range validationErrors {
			println(v.Error())
		}
	}
}
