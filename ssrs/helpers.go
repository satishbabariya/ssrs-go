package ssrs

import "strings"

func odataIdentifier(id string) string {
	sanitized := strings.ReplaceAll(id, "'", "''")
	return "('" + sanitized + "')"
}
