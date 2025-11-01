package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"qcommerce-products-service/internal/utils"
	"strings"

	"github.com/go-playground/validator/v10"
)

func (h *BaseHTTPHandler) ResponseWithJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *BaseHTTPHandler) ResponseWithErrorMessage(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (h *BaseHTTPHandler) ResponseWithResouseNotFound(w http.ResponseWriter, resource string) {
	h.ResponseWithCustomError(w, http.StatusNotFound, *utils.NewDomainError(
		utils.ResourceNotFoundError,
		resource+" not found",
		nil,
	))
}

// Function to respond with a custom domain error
func (h *BaseHTTPHandler) ResponseWithCustomError(w http.ResponseWriter, status int, domainErr utils.DomainError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(domainErr.StatusCode)
	code := strings.ToUpper(string(domainErr.Code))
	json.NewEncoder(w).Encode(map[string]string{"error": domainErr.Message, "code": code})
}

func (h *BaseHTTPHandler) ResponseWithValidationError(w http.ResponseWriter, status int, errors utils.ValidationErrors) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{"errors": errors})
}

func (h *BaseHTTPHandler) ResponseWithError(w http.ResponseWriter, err error) {
	if err == io.EOF {
		h.ResponseWithCustomError(w, http.StatusBadRequest, *utils.NewDomainError(
			utils.BodyIsRequiredError,
			"request body is required",
			nil,
		))
	} else if domainErr, ok := err.(*utils.DomainError); ok {
		h.ResponseWithCustomError(w, domainErr.StatusCode, *domainErr)
	} else if _, ok := err.(*validator.InvalidValidationError); ok {
		h.ResponseWithCustomError(w, http.StatusBadRequest, *utils.NewDomainError(
			utils.BodyIsRequiredError,
			"Invalid request body",
			nil,
		))
	} else if netErr, ok := err.(interface{ Timeout() bool }); ok && netErr.Timeout() {
		h.ResponseWithCustomError(w, http.StatusRequestTimeout, *utils.NewDomainError(
			utils.TimeoutError,
			"request timeout",
			nil,
		))
	} else {
		h.ResponseWithErrorMessage(w, http.StatusBadRequest, err.Error())
		return
	}
}
