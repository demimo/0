package service

import "backend/internal/platform"

var (
	ErrSelfMessage = platform.NewError(400, "нельзя написать самому себе")
)
