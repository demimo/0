package service

import "backend/internal/platform"

var (
	ErrLoginTaken         = platform.NewError(409, "логин уже занят")
	ErrInvalidCredentials = platform.NewError(401, "неверный логин или пароль")
	ErrUnauthorized       = platform.NewError(401, "не авторизован")
	// неверный текущий пароль; не 401, чтобы фронтенд не разлогинил пользователя
	ErrWrongPassword   = platform.NewError(403, "неверный текущий пароль")
	ErrNotImage        = platform.NewError(400, "аватар должен быть картинкой")
	ErrTooManyAttempts = platform.NewError(429, "слишком много неудачных попыток входа, попробуйте через 15 минут")
)
