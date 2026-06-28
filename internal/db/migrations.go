package db

import "database/sql"

func migrate(database *sql.DB) error {
	var version int
	database.QueryRow("PRAGMA user_version").Scan(&version)
	if version < 1 {
		if _, err := database.Exec(schema); err != nil {
			return err
		}
		database.Exec("PRAGMA user_version = 1")
	}
	return nil
}

const schema = `
CREATE TABLE IF NOT EXISTS entries (
    id          TEXT PRIMARY KEY,
    date        TEXT NOT NULL,
    project     TEXT NOT NULL,
    company     TEXT,
    role        TEXT,
    trigger     TEXT NOT NULL,
    commits     TEXT,
    note        TEXT,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS measurements (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    entry_id        TEXT REFERENCES entries(id),
    project         TEXT NOT NULL,
    what            TEXT NOT NULL,
    before_value    TEXT,
    after_value     TEXT,
    improvement     TEXT,
    method          TEXT,
    estimated       BOOLEAN DEFAULT FALSE,
    open            BOOLEAN DEFAULT TRUE,
    created_at      DATETIME DEFAULT CURRENT_TIMESTAMP,
    closed_at       DATETIME
);

CREATE TABLE IF NOT EXISTS tickets (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    entry_id    TEXT REFERENCES entries(id),
    ticket_id   TEXT,
    title       TEXT,
    url         TEXT
);

CREATE TABLE IF NOT EXISTS bullets (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    project     TEXT NOT NULL,
    company     TEXT,
    period      TEXT,
    format      TEXT NOT NULL,
    content     TEXT NOT NULL,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_entries_project ON entries(project);
CREATE INDEX IF NOT EXISTS idx_entries_date ON entries(date);
CREATE INDEX IF NOT EXISTS idx_measurements_project ON measurements(project);
CREATE INDEX IF NOT EXISTS idx_measurements_open ON measurements(open);
`
