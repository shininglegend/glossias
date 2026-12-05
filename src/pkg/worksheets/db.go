package worksheets

import (
	"database/sql"
	"errors"
	"fmt"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// queries is the SQLC handle. SetDB points it at the same connection the
// models package uses, including the transaction stored on the context.
var queries *db.Queries

var (
	// ErrNotFound is returned when a worksheet row does not exist.
	ErrNotFound = errors.New("not found")
	// ErrConflict is returned when a save loses an optimistic version check.
	ErrConflict = errors.New("edit conflict")
	// ErrInvalid is returned when a worksheet value fails validation.
	ErrInvalid = errors.New("invalid worksheet data")
	// ErrNoDatabase is returned when SetDB has not been called.
	ErrNoDatabase = errors.New("database not initialized")
	// ErrLocked is returned when an autosave or a check cannot change the row:
	// the answer is no longer in the saved state, or its checks are used up.
	ErrLocked = errors.New("response is locked")
	// ErrWorksheetHasAnswers is returned when a worksheet that already has
	// student work would be deleted.
	ErrWorksheetHasAnswers = errors.New("worksheet has student answers")
	// ErrChartHasCells is returned when a chart that already has student cells
	// would be deleted.
	ErrChartHasCells = errors.New("chart has student cells")
	// ErrItemHasAnswers is returned when an item that already has answers
	// would change type.
	ErrItemHasAnswers = errors.New("item has student answers")
	// ErrLanguageLocked is returned when a save would change the language of
	// a worksheet students have answered: graded marks and answer
	// normalization depend on it.
	ErrLanguageLocked = errors.New("students have answered this worksheet, so its language cannot change")
	// ErrDuplicateCode is returned when a worksheet code is already used in
	// the course. It wraps models.ErrDuplicate.
	ErrDuplicateCode = fmt.Errorf("%w: worksheet code", models.ErrDuplicate)
)

// worksheetCodeConstraint is the UNIQUE (course_id, code) key from 00020.
const worksheetCodeConstraint = "worksheets_course_id_code_key"

// SetDB points the worksheet package at a database connection. Pass the same
// value main passes to models.SetDB.
func SetDB(d any) {
	conn, ok := d.(db.DBTX)
	if !ok {
		queries = nil
		return
	}
	queries = db.New(&models.ContextTxRouter{Base: conn})
}

func ready() error {
	if queries == nil {
		return ErrNoDatabase
	}
	return nil
}

func dbErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// writeErr maps a unique violation to ErrDuplicate and a foreign-key
// violation to ErrInvalid. Other errors pass through.
func writeErr(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.Code {
	case "23505":
		if pgErr.ConstraintName == worksheetCodeConstraint {
			return ErrDuplicateCode
		}
		return fmt.Errorf("%w: %s", models.ErrDuplicate, pgErr.ConstraintName)
	case "23503":
		return fmt.Errorf("%w: %s", ErrInvalid, pgErr.ConstraintName)
	default:
		return err
	}
}
