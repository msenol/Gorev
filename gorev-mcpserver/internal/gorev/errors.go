package gorev

import (
	"context"
	"database/sql"
	"errors"

	"github.com/msenol/gorev/internal/i18n"
)

// InvalidInputError reports a mistake of the caller: options or a file that an export
// or an import cannot work with, such as a path that is missing or a format that is
// unknown, or a short ID that names more than one task. The fault is the caller's: the
// REST API answers it with 400.
type InvalidInputError struct {
	Message string
}

func (e *InvalidInputError) Error() string {
	return e.Message
}

// IsInvalidInput says whether an error is a mistake of the caller, as InvalidInputError
// reports it. Its message is the answer already: nothing wraps it
func IsInvalidInput(err error) bool {
	var invalid *InvalidInputError
	return errors.As(err, &invalid)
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
