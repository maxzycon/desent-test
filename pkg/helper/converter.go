package helper

import (
	"strings"
)

// ConvertArrayStringToSlice converts a string in format ['value1', 'value2'] to []string
func ConvertArrayStringToSlice(input string) []string {
	// Remove the square brackets
	input = strings.Trim(input, "[]")

	// Split by comma and trim spaces and quotes
	parts := strings.Split(input, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		// Trim spaces and quotes
		clean := strings.Trim(part, " '")
		if clean != "" {
			result = append(result, clean)
		}
	}

	return result
}

func StringConv(input *string) string {
	if input == nil {
		return "-"
	}
	return *input
}
