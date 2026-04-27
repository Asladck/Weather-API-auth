package apperrors

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound               = errors.New("resource not found")
	ErrAlreadyExists          = errors.New("resource already exists")
	ErrInvalidInput           = errors.New("invalid input")
	ErrExternalAPI            = errors.New("external API error")
	ErrUserDeleted            = errors.New("user has been deleted")
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrRestoreWindowExpired   = errors.New("restore window expired")
	ErrAccountDeleted         = errors.New("account deleted")
	ErrAccountRestoreRequired = errors.New("account exists and can be restored")
)

// ValidationError представляет ошибку валидации для одного поля.
// swagger:model ValidationError
type ValidationError struct {
	// Field — имя поля, в котором произошла ошибка
	Field string `json:"field"`
	// Message — сообщение об ошибке
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

func (e *ValidationError) Is(target error) bool {
	return target == ErrInvalidInput
}

func Wrap(sentinel error, format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	return fmt.Errorf("%w: %s", sentinel, msg)
}
