package worksheets

import (
	"database/sql"
	"errors"

	"glossias/src/pkg/generated/db"
	"glossias/src/pkg/models"

	"github.com/jackc/pgx/v5"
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
)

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
