package httprequest

import (
	"errors"
)

var (
	ErrUsernameLength            = errors.New("error length username")
	ErrUsernameInvalidCharacters = errors.New("error characters")
)

func ValidationSignUpRequest(req *SignUpRequest) error {

	//TODO: ДОПИСАТЬ ПРАВИЛА ВАЛИДАЦИИ
	return nil

}

func ValidationLoginRequest(req *LoginRequest) error {

	//TODO: ДОПИСАТЬ ПРАВИЛА ВАЛИДАЦИИ
	return nil

}
