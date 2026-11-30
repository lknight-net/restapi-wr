package httprequest

import (
	"errors"
	"unicode/utf8"
)

var (
	ErrUsernameLength            = errors.New("error length username")
	ErrUsernameInvalidCharacters = errors.New("error characters")
)

func ValidationSignUpRequest(req *SignUpRequest) error {
	if utf8.RuneCountInString(req.Username) < 1 ||
		utf8.RuneCountInString(req.Username) > 12 {
		return ErrUsernameLength
	}

	if containsInvalidCharacters(req.Username) {
		return ErrUsernameInvalidCharacters
	}

	//TODO: ДОПИСАТЬ ПРАВИЛА ВАЛИДАЦИИ
	return nil

}

func containsInvalidCharacters(s string) bool {
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			r == '_') {
			return true
		}
	}

	return false
}
