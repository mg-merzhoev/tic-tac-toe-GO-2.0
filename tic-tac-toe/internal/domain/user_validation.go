package domain

import (
	"fmt"
	"regexp"
	"unicode/utf8"
)

const (
	MinLoginLen = 3
	MaxLoginLen = 32

	MinPasswordLen = 8
	// MaxPasswordBytes — максимальная длина пароля в байтах (предел bcrypt).
	MaxPasswordBytes = 72
)

// loginRe — допустимые символы логина (двоеточие запрещено).
var loginRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// Validate проверяет формат логина и пароля при регистрации.
// Возвращает ErrInvalidLogin / ErrInvalidPassword с описанием причины.
func (r SignUpRequest) Validate() error {
	if n := utf8.RuneCountInString(r.Login); n < MinLoginLen || n > MaxLoginLen {
		return fmt.Errorf("%w: length must be %d..%d characters", ErrInvalidLogin, MinLoginLen, MaxLoginLen)
	}
	if !loginRe.MatchString(r.Login) {
		return fmt.Errorf("%w: only latin letters, digits, '_', '.' and '-' are allowed", ErrInvalidLogin)
	}

	if n := utf8.RuneCountInString(r.Password); n < MinPasswordLen {
		return fmt.Errorf("%w: must be at least %d characters", ErrInvalidPassword, MinPasswordLen)
	}
	if len(r.Password) > MaxPasswordBytes {
		return fmt.Errorf("%w: must be at most %d bytes", ErrInvalidPassword, MaxPasswordBytes)
	}
	return nil
}
