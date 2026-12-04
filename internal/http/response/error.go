package response

import (
	"encoding/json/v2"
	"net/http"
)

const (
	ErrorEmailAlreadyExist = "01"

	ErrorUnauthorized = "07"
	ErrorValidation   = "08"
	ErrorUnknown      = "09"
)

type DataErrorResponse struct {
	TypeResponse     string `json:"type_response"`
	ErrorCode        string `json:"code"`
	ErrorDescription string `json:"description"`
}

func NewDataErrorResponse(errorCode string, errorDescription string) DataErrorResponse {
	return DataErrorResponse{
		TypeResponse:     "error",
		ErrorCode:        errorCode,
		ErrorDescription: errorDescription,
	}
}

func WriteError(w http.ResponseWriter, status int, data DataErrorResponse) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_, err = w.Write(body)
	return err
}
