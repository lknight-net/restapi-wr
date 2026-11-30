package controller

import (
	"encoding/json"
	"net/http"
)

const (
	ErrorEmailAlreadyExist = "01"
)

type ErrorResponse struct {
	W      http.ResponseWriter
	Status int
	Data   DataErrorResponse
}

type DataErrorResponse struct {
	TypeResponse     string `json:"type_response"`
	ErrorCode        int    `json:"code"`
	ErrorDescription string `json:"description"`
}

func NewDataErrorResponse(errorCode int, errorDescription string) *DataErrorResponse {
	return &DataErrorResponse{
		TypeResponse:     "error",
		ErrorCode:        errorCode,
		ErrorDescription: errorDescription,
	}
}

func NewErrorResponse(w http.ResponseWriter, status int, data DataErrorResponse) *ErrorResponse {
	return &ErrorResponse{
		W:      w,
		Status: status,
		Data:   data,
	}
}

func (er *ErrorResponse) WriteJSON() {
	er.W.Header().Set("Content-Type", "application/json")
	er.W.WriteHeader(er.Status)

	if err := json.NewEncoder(er.W).Encode(er.Data); err != nil {
		return
	}
}
