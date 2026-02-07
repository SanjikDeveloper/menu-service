package errors

import (
	"fmt"
	"net/http"
)

// ErrorType - тип ошибки для правильной обработки
type ErrorType string

const (
	ErrorTypeNotFound   ErrorType = "not_found"
	ErrorTypeValidation ErrorType = "validation"
	ErrorTypeInternal   ErrorType = "internal"
	ErrorTypeExternal   ErrorType = "external" // Ошибка внешнего сервиса
)

// AppError - структурированная ошибка приложения
// Почему своя структура? Можно добавить метаданные, трейсинг, логирование
type AppError struct {
	Type    ErrorType
	Message string
	Err     error
	Code    int // HTTP код
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// NewNotFound - ошибка "не найдено"
func NewNotFound(resource string) *AppError {
	return &AppError{
		Type:    ErrorTypeNotFound,
		Message: fmt.Sprintf("%s not found", resource),
		Code:    http.StatusNotFound,
	}
}

// NewValidation - ошибка валидации
func NewValidation(message string) *AppError {
	return &AppError{
		Type:    ErrorTypeValidation,
		Message: message,
		Code:    http.StatusBadRequest,
	}
}

// NewInternal - внутренняя ошибка
func NewInternal(message string, err error) *AppError {
	return &AppError{
		Type:    ErrorTypeInternal,
		Message: message,
		Err:     err,
		Code:    http.StatusInternalServerError,
	}
}

// NewExternal - ошибка внешнего сервиса
func NewExternal(service string, err error) *AppError {
	return &AppError{
		Type:    ErrorTypeExternal,
		Message: fmt.Sprintf("external service %s error", service),
		Err:     err,
		Code:    http.StatusBadGateway,
	}
}
