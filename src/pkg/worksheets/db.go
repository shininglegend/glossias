package worksheets

import (
	"database/sql"
	"errors"

	"glossias/src/pkg/database"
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
)

// SetDB points the worksheet package at a database connection. Pass the same
// value main passes to models.SetDB.
func SetDB(d any) {
	switch conn := d.(type) {
	case db.DBTX:
		queries = db.New(&models.ContextTxRouter{Base: conn})
	case *database.MockDBTX:
		queries = db.New(conn)
	case *database.ReconnectableDBTX:
		queries = db.New(&models.ContextTxRouter{Base: conn})
	default:
		queries = nil
	}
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
