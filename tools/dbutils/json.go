package dbutils

import (
	"fmt"
	"strings"
)

// JSONEach returns a PostgreSQL equivalent of SQLite's json_each.
// In PostgreSQL we use jsonb_array_elements_text() for arrays.
func JSONEach(column string) string {
	return fmt.Sprintf(
		`jsonb_array_elements_text(CASE WHEN jsonb_typeof([[%s]]::jsonb) = 'array' THEN [[%s]]::jsonb ELSE jsonb_build_array([[%s]]) END)`,
		column, column, column,
	)
}

// JSONArrayLength returns the PostgreSQL equivalent of SQLite's json_array_length.
//
// It works with both json and non-json column values.
//
// Returns 0 for empty string or NULL column values.
func JSONArrayLength(column string) string {
	return fmt.Sprintf(
		`jsonb_array_length(CASE WHEN jsonb_typeof([[%s]]::jsonb) = 'array' THEN [[%s]]::jsonb ELSE (CASE WHEN [[%s]] = '' OR [[%s]] IS NULL THEN '[]'::jsonb ELSE jsonb_build_array([[%s]]) END) END)`,
		column, column, column, column, column,
	)
}

// JSONExtract returns a PostgreSQL equivalent of SQLite's JSON_EXTRACT.
func JSONExtract(column string, path string) string {
	if path == "" {
		return fmt.Sprintf("([[%s]]::jsonb)", column)
	}

	// Convert dot-separated path to PostgreSQL jsonb extraction
	// e.g., "a.b.c" -> '{a,b,c}'
	// e.g., "[0]" -> '{0}'
	pgPath := convertJSONPathToPostgres(path)

	return fmt.Sprintf(
		"(CASE WHEN [[%s]] IS NOT NULL AND [[%s]]::text != '' THEN ([[%s]]::jsonb#>>'{%s}') ELSE NULL END)",
		column,
		column,
		column,
		pgPath,
	)
}

// convertJSONPathToPostgres converts a SQLite-style JSON path to PostgreSQL path elements.
// Examples:
//
//	"a.b.c" -> "a,b,c"
//	"[0]" -> "0"
//	"a.b[0].c" -> "a,b,0,c"
func convertJSONPathToPostgres(path string) string {
	// Remove leading dot if present
	path = strings.TrimPrefix(path, ".")

	// Replace array notation [N] with .N
	result := strings.NewReplacer(
		"[", ".",
		"]", "",
	).Replace(path)

	// Split by dots and rejoin with commas for PostgreSQL path syntax
	parts := strings.Split(result, ".")
	var cleaned []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			cleaned = append(cleaned, p)
		}
	}

	return strings.Join(cleaned, ",")
}
