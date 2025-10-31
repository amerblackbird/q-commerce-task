package utils

import (
	"regexp"

	"github.com/google/uuid"
)

func ValidateUUID(value string) bool {
	_, err := uuid.Parse(value)
	return err == nil
}

func ValidateSortBy(value string) bool {
	// Basic validation for sort by format: field+asc or field+desc
	if value == "" {
		return false
	}
	pattern := `^([a-zA-Z_]+(\+(asc|desc))?)(,([a-zA-Z_]+(\+(asc|desc))?))*$`
	matched, _ := regexp.MatchString(pattern, value)
	return matched
}
