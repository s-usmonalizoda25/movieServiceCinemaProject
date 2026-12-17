package errs

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrInvalidAgeLimit  = errors.New("invalid age limit")
	ErrTitleEmpty       = errors.New("title cannot be empty")
	ErrDurationInvalid  = errors.New("duration must be positive")
	ErrDescriptionShort = errors.New("description is too short")
	ErrNotFound         = errors.New("movie not found")
	ErrInternalServer   = errors.New("internal server error")
)

const (
	MsgFailedCreate = "failed to create movie"
	MsgFailedGet    = "failed to get movie"
	MsgFailedUpdate = "failed to update movie"
	MsgFailedDelete = "failed to delete movie"
)

// MapToGRPC переводит ошибки сервиса в gRPC-статусы. Внутренние детали клиенту не отдаём.
func MapToGRPC(err error) error {
	switch {
	case errors.Is(err, ErrInvalidAgeLimit),
		errors.Is(err, ErrTitleEmpty),
		errors.Is(err, ErrDurationInvalid),
		errors.Is(err, ErrDescriptionShort):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, ErrNotFound.Error())
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}

// IsClientError — ошибка вызвана запросом клиента, а не сбоем сервиса.
// Такие ошибки не нужно логировать как Error.
func IsClientError(err error) bool {
	return status.Code(MapToGRPC(err)) != codes.Internal
}
