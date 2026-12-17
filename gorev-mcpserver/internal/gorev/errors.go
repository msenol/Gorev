package gorev

import (
	"context"
	"database/sql"

	"github.com/msenol/gorev/internal/i18n"
)

// InvalidInputError reports options or a file that an export or an import cannot
// work with, such as a path that is missing or a format that is unknown. The fault
// is the caller's: the REST API answers it with 400.
type InvalidInputError struct {
	Message string
}

func (e *InvalidInputError) Error() string {
	return e.Message
}

// invalidInput reports a caller's mistake in the language of the request
func invalidInput(ctx context.Context, key string, data map[string]interface{}) error {
	return &InvalidInputError{Message: i18n.TWithLang(i18n.FromContext(ctx), key, data)}
}

// NotFoundError says that there is no record with the ID or with the alias that was
// asked for. A lookup that fails for another reason returns that error as it is, so
// a caller can tell a missing record from a failed query.
type NotFoundError struct {
	Message string
}

func (e *NotFoundError) Error() string {
	return e.Message
}

// Unwrap makes errors.Is(err, sql.ErrNoRows) true for a record that is not found,
// as it is for a task or a project
func (e *NotFoundError) Unwrap() error {
	return sql.ErrNoRows
}
