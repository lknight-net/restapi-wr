package httpresponse

import (
	"encoding/json/v2"
	"net/http"
)

type DataResponse struct {
	TypeResponse string `json:"type_response"`
	Description  any    `json:"description"`
}

func NewDataResponse(description any) *DataResponse {
	return &DataResponse{
		TypeResponse: "message",
		Description:  description,
	}
}

func WriteData(w http.ResponseWriter, status int, data *DataResponse) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_, err = w.Write(body)
	return err
}

type TokensResponse struct {
	AccessToken  string `json:"access_token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
}
