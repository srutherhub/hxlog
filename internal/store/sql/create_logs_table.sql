	CREATE TABLE IF NOT EXISTS logs (
		id         INTEGER PRIMARY KEY,
		command    TEXT NOT NULL,
		directory  TEXT NOT NULL,
		exit_code  INTEGER,
		started_at INTEGER,
		ended_at   INTEGER,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP
	);
