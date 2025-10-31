package utils

import (
	"errors"
	"fmt"
)

type UserError string

const (
	UserErrorDatabaseError      UserError = "database_error"
	UserErrorUnauthorized       UserError = "unauthorized"
	UserErrorInvalidInput       UserError = "invalid_input"
	LoginNotFoundError          UserError = "login_not_found"

	// Http Status Codes
	UserErrorBadRequest          UserError = "bad_request"
	UserErrorNotFound            UserError = "not_found"
	UserErrorInternalServerError UserError = "internal_server_error"
	UserErrorMethodNotAllowed    UserError = "method_not_allowed"
	UserErrorConflict            UserError = "conflict"
	UserErrorTooManyRequests     UserError = "too_many_requests"
	UserErrorServiceUnavailable  UserError = "service_unavailable"
	InvalidBodyError             UserError = "invalid_body_error"
	UserNotFoundError            UserError = "user_not_found_error"
	UserNotActiveError           UserError = "user_not_active_error"

	// Resource
	ResourceNotFoundError UserError = "resource_not_found_error"
	ResourceConflictError UserError = "resource_conflict_error"
	InvalidResourceError  UserError = "invalid_resource_error"
	UnableToProcessError  UserError = "unable_to_process_error"
	UnableToUpdateError   UserError = "unable_to_update_error"
	UnableToDeleteError   UserError = "unable_to_delete_error"
	UnableToCreateError   UserError = "unable_to_create_error"
	UnableToFetchError    UserError = "unable_to_fetch_error"

	// Form validation
	InvalidInputError      UserError = "invalid_input_error"
	UnableToMarshalError   UserError = "unable_to_marshal_error"
	UnableToUnmarshalError UserError = "unable_to_unmarshal_error"

	// Connection
	DatabaseConnectionError UserError = "database_connection_error"
	CacheConnectionError    UserError = "cache_connection_error"
	ExternalServiceError    UserError = "external_service_error"
	BucketConnectionError   UserError = "bucket_connection_error"

	// Params
	MissingParameterError UserError = "missing_parameter_error"
	BodyIsRequiredError   UserError = "body_is_required_error"
)

type DomainError struct {
	Code    UserError `json:"code"`
	Message string    `json:"message"`
	Err     error     `json:"-"`
}

func (e *DomainError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s → %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *UserError) Error() string {
	return string(*e)
}

func NewDomainError(code UserError, message string, err error) *DomainError {
	if err == nil {
		return &DomainError{
			Code:    code,
			Message: message,
			Err:     errors.New(message),
		}
	}
	return &DomainError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}
