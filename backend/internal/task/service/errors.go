package service

import "backend/internal/platform"

var (
	ErrNotParticipant       = platform.NewError(403, "менять задачу могут только постановщик, ответственный, владелец и админ")
	ErrBadStatus            = platform.NewError(400, "статус может быть только new, in_progress или done")
	ErrResponsibleNotMember = platform.NewError(400, "ответственный должен быть участником компании")
)
