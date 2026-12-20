package gorev

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/msenol/gorev/internal/constants"
	"github.com/msenol/gorev/internal/i18n"
)

// InvalidInputError reports a mistake of the caller: a value outside the ones the
// server works with, such as a status or a priority a task cannot have, a date in
// another form or a short ID that names more than one task; or an operation the state
// of the workspace refuses, such as a link that would close a circle, a task that would
// start while it waits for one that is not completed, or a task that would be deleted
// under its subtasks. The fault is the caller's: the REST API answers it with 400, and
// a tool of the MCP server with its message.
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

// TemplateValuesError reports the mistake of a caller that gives a template values it
// cannot use: its required fields which are missing or blank are named apart, so that a
// tool can answer with the list of what the template needs and an example
type TemplateValuesError struct {
	Message       string
	MissingFields []string
}

func (e *TemplateValuesError) Error() string {
	return e.Message
}

// Unwrap makes the mistake an InvalidInputError, which the REST API answers with 400
func (e *TemplateValuesError) Unwrap() error {
	return &InvalidInputError{Message: e.Message}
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

// durumHatasi reports the mistake of a caller that gives a task a status that is not
// one of the four a task has, and answers nil when the status is one of them
func durumHatasi(ctx context.Context, durum string) error {
	if constants.IsValidTaskStatus(durum) {
		return nil
	}
	return invalidInput(ctx, "error.invalidStatus", map[string]interface{}{
		"Status":        durum,
		"ValidStatuses": strings.Join(constants.GetValidTaskStatuses(), ", "),
	})
}

// oncelikHatasi reports the mistake of a caller that gives a task a priority that is
// not one of the three a task has, and answers nil when the priority is one of them
func oncelikHatasi(ctx context.Context, oncelik string) error {
	if constants.IsValidPriority(oncelik) {
		return nil
	}
	return invalidInput(ctx, "error.invalidPriority", map[string]interface{}{
		"Priority":        oncelik,
		"ValidPriorities": strings.Join(constants.GetValidPriorities(), ", "),
	})
}
