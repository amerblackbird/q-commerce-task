package utils

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type DomainErrorType string

const (
	UserErrorDatabaseError DomainErrorType = "database_error"
	UserErrorUnauthorized  DomainErrorType = "unauthorized"
	UserErrorInvalidInput  DomainErrorType = "invalid_input"
	LoginNotFoundError     DomainErrorType = "login_not_found"

	// Http Status Codes
	UserErrorBadRequest          DomainErrorType = "bad_request"
	UserErrorNotFound            DomainErrorType = "not_found"
	UserErrorInternalServerError DomainErrorType = "internal_server_error"
	UserErrorMethodNotAllowed    DomainErrorType = "method_not_allowed"
	UserErrorConflict            DomainErrorType = "conflict"
	UserErrorTooManyRequests     DomainErrorType = "too_many_requests"
	UserErrorServiceUnavailable  DomainErrorType = "service_unavailable"
	InvalidBodyError             DomainErrorType = "invalid_body_error"
	UserNotFoundError            DomainErrorType = "user_not_found_error"
	UserNotActiveError           DomainErrorType = "user_not_active_error"

	// Resource
	ResourceNotFoundError      DomainErrorType = "resource_not_found_error"
	ResourceConflictError      DomainErrorType = "resource_conflict_error"
	ResourceAlreadyExistsError DomainErrorType = "resource_already_exists_error"
	InvalidResourceError       DomainErrorType = "invalid_resource_error"
	UnableToProcessError       DomainErrorType = "unable_to_process_error"
	UnableToUpdateError        DomainErrorType = "unable_to_update_error"
	UnableToDeleteError        DomainErrorType = "unable_to_delete_error"
	UnableToCreateError        DomainErrorType = "unable_to_create_error"
	UnableToFetchError         DomainErrorType = "unable_to_fetch_error"

	// Form validation
	InvalidInputError      DomainErrorType = "invalid_input_error"
	UnableToMarshalError   DomainErrorType = "unable_to_marshal_error"
	UnableToUnmarshalError DomainErrorType = "unable_to_unmarshal_error"

	// Connection
	DatabaseConnectionError DomainErrorType = "database_connection_error"
	CacheConnectionError    DomainErrorType = "cache_connection_error"
	ExternalServiceError    DomainErrorType = "external_service_error"
	BucketConnectionError   DomainErrorType = "bucket_connection_error"

	// Params
	MissingParameterError DomainErrorType = "missing_parameter_error"
	BodyIsRequiredError   DomainErrorType = "body_is_required_error"

	// Servie
	ServiceUnavailableError DomainErrorType = "service_unavailable_error"

	// Timeout
	TimeoutError DomainErrorType = "timeout_error"
)

type DomainError struct {
	Code       DomainErrorType `json:"code"`
	Message    string          `json:"message"`
	Err        error           `json:"-"`
	StatusCode int             `json:"-"`
}

func (e *DomainError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s → %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *DomainErrorType) Error() string {
	return string(*e)
}

func NewDomainError(code DomainErrorType, message string, err error) *DomainError {
	if err == nil {
		return &DomainError{
			Code:       code,
			Message:    message,
			Err:        errors.New(message),
			StatusCode: http.StatusBadRequest,
		}
	}
	return &DomainError{
		Code:       code,
		Message:    message,
		Err:        err,
		StatusCode: http.StatusBadRequest,
	}
}

func NewDomainErrorWithStatus(code DomainErrorType, message string, err error, statusCode int) *DomainError {
	if err == nil {
		return &DomainError{
			Code:       code,
			Message:    message,
			Err:        errors.New(message),
			StatusCode: statusCode,
		}
	}
	return &DomainError{
		Code:       code,
		Message:    message,
		Err:        err,
		StatusCode: statusCode,
	}
}

func ParseError(err error, message *string) error {
	msg := err.Error()
	if message != nil {
		msg = *message
	}
	if strings.Contains(err.Error(), "no such host") {
		return NewDomainErrorWithStatus(
			ServiceUnavailableError,
			msg,
			err,
			http.StatusServiceUnavailable,
		)
	}

	return nil
}
