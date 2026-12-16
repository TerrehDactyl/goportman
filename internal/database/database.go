package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
}

func Open() (*DB, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	dbDir := filepath.Join(configDir, "goportman")

	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return nil, err
	}

	dbPath := filepath.Join(dbDir, "goportman.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// SQLite works well with one connection for a small desktop app.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	if err := createTables(db); err != nil {
		db.Close()
		return nil, err
	}

	return &DB{db}, nil
}

func createTables(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS tickers (
		symbol TEXT PRIMARY KEY,
		name TEXT NOT NULL DEFAULT '',
		shares REAL NOT NULL DEFAULT 0,
		price REAL NOT NULL DEFAULT 0,
		goal REAL NOT NULL DEFAULT 0,
		currentValue REAL NOT NULL DEFAULT 0,
		remainingShares REAL NOT NULL DEFAULT 0,
		remainingCost REAL NOT NULL DEFAULT 0
	);
	`

	_, err := db.Exec(query)
	return err
}

func (db *DB) CreateTicker(t Asset) error {
	t.Symbol = strings.ToUpper(strings.TrimSpace(t.Symbol))

	query := `
	INSERT INTO tickers (symbol, name, shares, goal, currentValue, 
	remainingShares, remainingCost)
	VALUES (?, ?, ?, ?, ?)
	`

	_, err := db.Exec(
		query,
		t.Symbol,
		t.Name,
		t.Shares,
		t.Price,
		t.Goal,
		t.CurrentValue,
		t.RemainingShares,
		t.RemainingCost,
	)

	return err
}

func (db *DB) GetTicker(symbol string) (Asset, error) {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))

	query := `
	SELECT symbol, name, shares, price, goal, currentValue, remainingShares, remainingCost
	FROM tickers
	WHERE symbol = ?
	`

	var t Asset

	err := db.QueryRow(query, symbol).Scan(
		&t.Symbol,
		&t.Name,
		&t.Shares,
		&t.Price,
		&t.Goal,
		&t.CurrentValue,
		&t.RemainingShares,
		&t.RemainingCost,
	)

	if err != nil {
		return Asset{}, err
	}

	return t, nil
}

func (db *DB) GetTickers() (map[string]Asset, error) {
	query := `
	SELECT symbol, name, shares, price, goal, currentValue, remainingShares, remainingCost
	FROM tickers
	ORDER BY symbol
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tickers := make(map[string]Asset)

	for rows.Next() {
		var t Asset

		err := rows.Scan(
			&t.Symbol,
			&t.Name,
			&t.Shares,
			&t.Price,
			&t.Goal,
			&t.CurrentValue,
			&t.RemainingShares,
			&t.RemainingCost,
		)
		if err != nil {
			return nil, err
		}

		tickers[t.Symbol] = t
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tickers, nil
}

func (db *DB) UpdateTicker(t Asset) error {
	t.Symbol = strings.ToUpper(strings.TrimSpace(t.Symbol))

	query := `
        INSERT INTO tickers (symbol, name, shares, price, goal)
        VALUES (?, ?, ?, ?, ?)
        ON CONFLICT(symbol) DO UPDATE SET
            name = excluded.name,
            shares = excluded.shares,
            price = excluded.price,
            goal = excluded.goal
    `

	_, err := db.Exec(
		query,
		t.Symbol,
		t.Name,
		t.Shares,
		t.Price,
		t.Goal,
		t.CurrentValue,
		t.RemainingShares,
		t.RemainingCost,
	)

	return err
}

func (db *DB) DeleteTicker(symbol string) error {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))

	result, err := db.Exec(
		"DELETE FROM tickers WHERE symbol = ?",
		symbol,
	)
	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if n == 0 {
		return sql.ErrNoRows
	}

	return nil
}
