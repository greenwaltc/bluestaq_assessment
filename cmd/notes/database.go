package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// schemaV1 creates the tables and seeds the initial roster. Alice and Bob
// are ordinary members of Blue and Red, Casey administers Blue, Red, and
// Green, and Devon starts without memberships. Notes belong to users.
// Deleting a note cascades to its user and team grants.
const schemaV1 = `
CREATE TABLE users (id TEXT PRIMARY KEY NOT NULL);
CREATE TABLE teams (id TEXT PRIMARY KEY NOT NULL);
CREATE TABLE memberships (
	team_id TEXT NOT NULL REFERENCES teams,
	user_id TEXT NOT NULL REFERENCES users,
	is_admin INTEGER NOT NULL CHECK (is_admin IN (0, 1)),
	PRIMARY KEY (team_id, user_id)
);
CREATE TABLE notes (
	id TEXT PRIMARY KEY NOT NULL,
	owner_id TEXT NOT NULL REFERENCES users,
	title TEXT NOT NULL,
	body TEXT NOT NULL
);
CREATE TABLE user_grants (
	note_id TEXT NOT NULL REFERENCES notes ON DELETE CASCADE,
	user_id TEXT NOT NULL REFERENCES users,
	role INTEGER NOT NULL CHECK (role IN (1, 2)),
	PRIMARY KEY (note_id, user_id)
);
CREATE TABLE team_grants (
	note_id TEXT NOT NULL REFERENCES notes ON DELETE CASCADE,
	team_id TEXT NOT NULL REFERENCES teams,
	role INTEGER NOT NULL CHECK (role IN (1, 2)),
	PRIMARY KEY (note_id, team_id)
);
INSERT INTO users (id) VALUES ('alice'), ('bob'), ('casey'), ('devon');
INSERT INTO teams (id) VALUES ('blue'), ('red'), ('green');
INSERT INTO memberships VALUES
	('blue','alice',0), ('red','alice',0),
	('blue','bob',0), ('red','bob',0),
	('blue','casey',1), ('red','casey',1), ('green','casey',1);
PRAGMA user_version = 1;
`

// openDatabase opens or creates dir/notes.sqlite, enables foreign key checks,
// and migrates the schema. The returned handle serializes request transactions
// so permission checks and writes share a consistent view of access. The caller
// owns the handle and must close it.
func openDatabase(ctx context.Context, dir string) (*sql.DB, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	path, err := filepath.Abs(filepath.Join(dir, "notes.sqlite"))
	if err != nil {
		return nil, err
	}
	name := url.URL{Scheme: "file", Path: path}
	query := name.Query()
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", "busy_timeout(5000)")
	query.Set("_txlock", "immediate")
	name.RawQuery = query.Encode()
	db, err := sql.Open("sqlite", name.String())
	if err != nil {
		return nil, err
	}
	// The local service serializes transactions so a write cannot use a stale access decision.
	db.SetMaxOpenConns(1)
	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// migrate initializes an unversioned database with schemaV1 in one
// transaction. It preserves existing version 1 data and returns an error
// for an unsupported version.
func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	switch version {
	case 0:
		if _, err := tx.ExecContext(ctx, schemaV1); err != nil {
			return err
		}
	case 1:
	default:
		return fmt.Errorf("unsupported database schema version %d", version)
	}
	return tx.Commit()
}
