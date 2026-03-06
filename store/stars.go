package store

import (
	"database/sql"
	"encoding/json"
	"time"
)

type StarRecord struct {
	ID        int
	StarredAt time.Time
	Data      json.RawMessage
}

type StarStore struct {
	db *sql.DB
}

func NewStarStore(db *sql.DB) *StarStore {
	return &StarStore{db: db}
}

func (s *StarStore) Upsert(id int, starredAt time.Time, data json.RawMessage) error {
	_, err := s.db.Exec(
		"INSERT INTO stars(id, starred_at, data) VALUES(?, ?, ?) ON CONFLICT(id) DO UPDATE SET starred_at = excluded.starred_at, data = excluded.data",
		id, starredAt, string(data),
	)
	return err
}

// LatestStarredAt returns the most recent starred_at time, or zero time if table is empty.
func (s *StarStore) LatestStarredAt() (time.Time, error) {
	var ts sql.NullString
	err := s.db.QueryRow("SELECT MAX(starred_at) FROM stars").Scan(&ts)
	if err != nil || !ts.Valid {
		return time.Time{}, err
	}
	t, err := time.Parse(time.RFC3339, ts.String)
	if err != nil {
		// Try without timezone
		t, err = time.Parse("2006-01-02T15:04:05Z", ts.String)
		if err != nil {
			return time.Time{}, err
		}
	}
	return t, nil
}

// All returns all star records ordered by starred_at DESC.
func (s *StarStore) All() ([]StarRecord, error) {
	rows, err := s.db.Query("SELECT id, starred_at, data FROM stars ORDER BY starred_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []StarRecord
	for rows.Next() {
		var rec StarRecord
		var ts string
		var data string
		if err := rows.Scan(&rec.ID, &ts, &data); err != nil {
			return nil, err
		}
		t, err := time.Parse(time.RFC3339, ts)
		if err != nil {
			t, err = time.Parse("2006-01-02T15:04:05Z", ts)
			if err != nil {
				return nil, err
			}
		}
		rec.StarredAt = t
		rec.Data = json.RawMessage(data)
		records = append(records, rec)
	}
	return records, rows.Err()
}

func (s *StarStore) Clear() error {
	_, err := s.db.Exec("DELETE FROM stars")
	return err
}
