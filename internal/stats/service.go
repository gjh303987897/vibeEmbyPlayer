package stats

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"vibeEmbyPlayer/internal/config"
)

type Service struct {
	db *sql.DB
}

type SessionStart struct {
	AccountID string
	ItemID    string
	ItemName  string
}

type Summary struct {
	TotalBytes     int64       `json:"totalBytes"`
	TotalSeconds   int64       `json:"totalSeconds"`
	TotalSessions  int64       `json:"totalSessions"`
	RecentSessions []Session   `json:"recentSessions"`
	ByAccount      []Aggregate `json:"byAccount"`
}

type Session struct {
	ID               int64  `json:"id"`
	AccountID        string `json:"accountId"`
	ItemID           string `json:"itemId"`
	ItemName         string `json:"itemName"`
	StartedAt        string `json:"startedAt"`
	EndedAt          string `json:"endedAt,omitempty"`
	DurationSeconds  int64  `json:"durationSeconds"`
	BytesTransferred int64  `json:"bytesTransferred"`
}

type Aggregate struct {
	Key           string `json:"key"`
	TotalBytes    int64  `json:"totalBytes"`
	TotalSeconds  int64  `json:"totalSeconds"`
	TotalSessions int64  `json:"totalSessions"`
}

func NewService(configService *config.Service) (*Service, error) {
	path := configService.WorkingPath("data", "stats.db")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open stats database: %w", err)
	}
	service := &Service{db: db}
	if err := service.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return service, nil
}

func (s *Service) StartSession(start SessionStart) (int64, error) {
	result, err := s.db.Exec(`
		insert into playback_sessions (account_id, item_id, item_name, started_at)
		values (?, ?, ?, ?)
	`, start.AccountID, start.ItemID, start.ItemName, time.Now().UTC().Format(time.RFC3339))
	if err != nil {
		return 0, fmt.Errorf("start playback session: %w", err)
	}
	return result.LastInsertId()
}

func (s *Service) AddBytes(sessionID int64, bytes int64) {
	if sessionID <= 0 || bytes <= 0 {
		return
	}
	_, _ = s.db.Exec(`update playback_sessions set bytes_transferred = bytes_transferred + ? where id = ?`, bytes, sessionID)
}

func (s *Service) EndSession(sessionID int64) error {
	if sessionID <= 0 {
		return nil
	}
	now := time.Now().UTC()
	_, err := s.db.Exec(`
		update playback_sessions
		set ended_at = ?,
		    duration_seconds = max(0, strftime('%s', ?) - strftime('%s', started_at))
		where id = ? and ended_at is null
	`, now.Format(time.RFC3339), now.Format(time.RFC3339), sessionID)
	if err != nil {
		return fmt.Errorf("end playback session: %w", err)
	}
	return nil
}

func (s *Service) Summary() (Summary, error) {
	var summary Summary
	if err := s.db.QueryRow(`
		select coalesce(sum(bytes_transferred), 0),
		       coalesce(sum(duration_seconds), 0),
		       count(*)
		from playback_sessions
	`).Scan(&summary.TotalBytes, &summary.TotalSeconds, &summary.TotalSessions); err != nil {
		return Summary{}, fmt.Errorf("load stats summary: %w", err)
	}

	rows, err := s.db.Query(`
		select id, account_id, item_id, item_name, started_at, coalesce(ended_at, ''),
		       duration_seconds, bytes_transferred
		from playback_sessions
		order by id desc
		limit 20
	`)
	if err != nil {
		return Summary{}, fmt.Errorf("load recent sessions: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var session Session
		if err := rows.Scan(&session.ID, &session.AccountID, &session.ItemID, &session.ItemName, &session.StartedAt, &session.EndedAt, &session.DurationSeconds, &session.BytesTransferred); err != nil {
			return Summary{}, fmt.Errorf("scan recent session: %w", err)
		}
		summary.RecentSessions = append(summary.RecentSessions, session)
	}

	aggregateRows, err := s.db.Query(`
		select account_id, coalesce(sum(bytes_transferred), 0), coalesce(sum(duration_seconds), 0), count(*)
		from playback_sessions
		group by account_id
		order by sum(bytes_transferred) desc
	`)
	if err != nil {
		return Summary{}, fmt.Errorf("load account aggregates: %w", err)
	}
	defer aggregateRows.Close()
	for aggregateRows.Next() {
		var aggregate Aggregate
		if err := aggregateRows.Scan(&aggregate.Key, &aggregate.TotalBytes, &aggregate.TotalSeconds, &aggregate.TotalSessions); err != nil {
			return Summary{}, fmt.Errorf("scan account aggregate: %w", err)
		}
		summary.ByAccount = append(summary.ByAccount, aggregate)
	}
	return summary, nil
}

func (s *Service) migrate() error {
	_, err := s.db.Exec(`
		create table if not exists playback_sessions (
			id integer primary key autoincrement,
			account_id text not null,
			item_id text not null,
			item_name text not null,
			started_at text not null,
			ended_at text,
			duration_seconds integer not null default 0,
			bytes_transferred integer not null default 0
		);
		create index if not exists idx_playback_sessions_account on playback_sessions(account_id);
		create index if not exists idx_playback_sessions_item on playback_sessions(item_id);
	`)
	if err != nil {
		return fmt.Errorf("migrate stats database: %w", err)
	}
	return nil
}
