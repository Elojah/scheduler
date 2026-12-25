-- start in Unix seconds, duration in seconds.
CREATE TABLE IF NOT EXISTS points (
	series   TEXT NOT NULL,
	start    INTEGER NOT NULL,
	duration INTEGER NOT NULL,
	value    REAL NOT NULL,
	unit     TEXT NOT NULL,
	PRIMARY KEY (series, start)
) STRICT, WITHOUT ROWID;

-- fetched_at is the last success, in Unix seconds, and error why it failed since, if it did.
CREATE TABLE IF NOT EXISTS sources (
	name       TEXT NOT NULL UNIQUE,
	fetched_at INTEGER,
	error      TEXT NOT NULL DEFAULT ''
) STRICT;
