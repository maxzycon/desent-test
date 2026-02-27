package helper

import (
	"fmt"
	"regexp"
	"strings"
)

type FieldExtractor struct {
	FieldName         string
	Pattern           string
	HideResponse      bool // If true, field won't show in FormatResponse() but still accessible via GetField()
	ActiveCopyFeature bool
}

type MappedResponse struct {
	Fields      map[string]string
	RawResponse string
	extractors  []FieldExtractor // Store extractors to know which fields to hide
}

type FormattedField struct {
	FieldName         string `json:"field_name"`
	Value             string `json:"value"`
	ActiveCopyFeature bool   `json:"active_copy_feature"`
}

// MapResponseWithRegex extracts data from response using dynamic regex patterns
func MapResponseWithRegex(response string, extractors []FieldExtractor) *MappedResponse {
	mapped := &MappedResponse{
		RawResponse: response,
		Fields:      make(map[string]string),
		extractors:  extractors, // Store extractors for later use
	}

	for _, extractor := range extractors {
		regex := regexp.MustCompile(extractor.Pattern)
		if matches := regex.FindStringSubmatch(response); len(matches) > 1 {
			mapped.Fields[extractor.FieldName] = strings.TrimSpace(matches[1])
		}
	}

	return mapped
}

// FormatResponse formats the mapped response as text, excluding hidden fields
func (m *MappedResponse) FormatResponse() string {
	var result strings.Builder

	// Create a map of hidden fields for quick lookup
	hiddenFields := make(map[string]bool)
	for _, extractor := range m.extractors {
		if extractor.HideResponse {
			hiddenFields[extractor.FieldName] = true
		}
	}

	// Format only non-hidden fields
	for key, value := range m.Fields {
		if value != "" && !hiddenFields[key] {
			result.WriteString(fmt.Sprintf("%s: %s\n", key, value))
		}
	}

	return strings.TrimSpace(result.String())
}

func (m *MappedResponse) FormatResponseToArray() []FormattedField {
	result := []FormattedField{}

	hiddenFields := make(map[string]bool)
	activeCopyFields := make(map[string]bool)
	for _, extractor := range m.extractors {
		if extractor.HideResponse {
			hiddenFields[extractor.FieldName] = true
		}

		if extractor.ActiveCopyFeature {
			activeCopyFields[extractor.FieldName] = true
		}
	}

	for key, value := range m.Fields {
		if value == "" || hiddenFields[key] {
			continue
		}

		result = append(result, FormattedField{
			FieldName:         key,
			Value:             value,
			ActiveCopyFeature: activeCopyFields[key],
		})
	}

	return result
}

// FormatResponseWithMask formats the response, showing masked values for hidden fields
func (m *MappedResponse) FormatResponseWithMask(maskChar string) string {
	var result strings.Builder

	if maskChar == "" {
		maskChar = "****"
	}

	// Create a map of hidden fields for quick lookup
	hiddenFields := make(map[string]bool)
	for _, extractor := range m.extractors {
		if extractor.HideResponse {
			hiddenFields[extractor.FieldName] = true
		}
	}

	// Format all fields, but mask hidden ones
	for key, value := range m.Fields {
		if value != "" {
			if hiddenFields[key] {
				result.WriteString(fmt.Sprintf("%s: %s\n", key, maskChar))
			} else {
				result.WriteString(fmt.Sprintf("%s: %s\n", key, value))
			}
		}
	}

	return strings.TrimSpace(result.String())
}

// GetField retrieves a specific field from the mapped response
// This works regardless of HideResponse setting
func (m *MappedResponse) GetField(fieldName string) string {
	return m.Fields[fieldName]
}

// IsFieldHidden checks if a field is marked as hidden
func (m *MappedResponse) IsFieldHidden(fieldName string) bool {
	for _, extractor := range m.extractors {
		if extractor.FieldName == fieldName {
			return extractor.HideResponse
		}
	}
	return false
}
