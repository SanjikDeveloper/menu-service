package handler

import (
	"menu-service/pkg/errors"
)

// handleError - обрабатывает ошибки и возвращает AppError
// Почему общая функция? Переиспользование кода, единообразная обработка ошибок
func handleError(err error) *errors.AppError {
	if appErr, ok := err.(*errors.AppError); ok {
		return appErr
	}
	return errors.NewInternal("internal server error", err)
}
