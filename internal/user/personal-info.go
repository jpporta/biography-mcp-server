package user

import (
	"encoding/json"

	"github.com/jpporta/joaoporta/internal/structs"
)

type address struct {
	Street       string `json:"street"`
	Number       int16  `json:"number"`
	Neighborhood string `json:"neighborhood"`
	City         string `json:"city"`
	State        string `json:"state"`
	ZipCode      string `json:"zip_code"`
}

type PersonalInfo struct {
	Name      string       `json:"name"`
	BirthDate structs.Date `json:"birth_data"`
	Email     string       `json:"email"`
	Phone     string       `json:"phone"`
	Address   []address    `json:"addresses"`
}

func personalInfo() PersonalInfo {
	var personalInfo PersonalInfo

	raw_data, err := Data.ReadFile("data/personal_info.json")
	if err != nil {
		panic(err)
	}
	err = json.Unmarshal(raw_data, &personalInfo)
	if err != nil {
		panic(err)
	}


	return personalInfo
}
