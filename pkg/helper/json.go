package helper

import (
	"encoding/json"
)

// PrettyJSON returns a pretty-printed JSON string
func PrettyJSON(v interface{}) string {
	prettyJSON, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return ""
	}
	return string(prettyJSON)
}
