package domain

import "errors"

var (
	// ErrUserExists — пользователь с таким логином уже зарегистрирован.
	ErrUserExists = errors.New("user already exists")

	// ErrUserNotFound — пользователя с таким логином нет.
	ErrUserNotFound = errors.New("user not found")

	// ErrInvalidCredentials — неверный или отсутствующий заголовок авторизации либо неверная пара логин/пароль (HTTP 401).
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrInvalidLogin — логин не прошёл валидацию формата.
	ErrInvalidLogin = errors.New("invalid login")

	// ErrInvalidPassword — пароль не прошёл валидацию формата.
	ErrInvalidPassword = errors.New("invalid password")
)
