package service

import "backend/internal/platform"

var (
	ErrAlreadyMember = platform.NewError(409, "пользователь уже участник этой компании")
	ErrNotMember     = platform.NewError(403, "вы не участник этой компании")
	ErrForbidden     = platform.NewError(403, "недостаточно прав")
	ErrOwner         = platform.NewError(409, "с владельцем так нельзя: сначала передайте владение другому участнику")
	ErrSelfTransfer  = platform.NewError(400, "нельзя передать владение самому себе")
	ErrBadRole       = platform.NewError(400, "роль может быть только admin или member")
)
