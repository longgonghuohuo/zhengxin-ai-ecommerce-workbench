package uuidutil

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

func Parse(value string, field string) (uuid.UUID, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return uuid.UUID{}, fmt.Errorf("%s不能为空", field)
	}

	parsed, err := uuid.Parse(trimmed)
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("%s格式无效", field)
	}

	return parsed, nil
}

func ParseOptional(value *string, field string) (*uuid.UUID, error) {
	if value == nil {
		return nil, nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil, nil
	}

	parsed, err := Parse(trimmed, field)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func ParseSlice(values []string, field string) ([]uuid.UUID, error) {
	if len(values) == 0 {
		return nil, nil
	}

	result := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		parsed, err := Parse(value, field)
		if err != nil {
			return nil, err
		}
		result = append(result, parsed)
	}

	return result, nil
}

func String(value *uuid.UUID) string {
	if value == nil {
		return ""
	}
	return value.String()
}
