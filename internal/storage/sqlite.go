package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// SQLiteStorage SQLite 存储
type SQLiteStorage struct {
	db *sql.DB
}

// NewSQLiteStorage 创建 SQLite 存储
func NewSQLiteStorage(dbPath string) (*SQLiteStorage, error) {
	// 确保目录存在
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("创建数据库目录失败: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	// SQLite 仅支持单写，开启 WAL 并放宽同步等级，设置 busy_timeout 以减少锁冲突
	if _, err := db.Exec(`PRAGMA journal_mode = WAL; PRAGMA synchronous = NORMAL; PRAGMA busy_timeout = 5000;`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("初始化 SQLite PRAGMA 失败: %w", err)
	}
	// 保守连接池，避免并发写放大锁冲突
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	s := &SQLiteStorage{db: db}
	if err := s.init(); err != nil {
		db.Close()
		return nil, err
	}

	return s, nil
}

// init 初始化数据库表
func (s *SQLiteStorage) init() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS live_sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			uid INTEGER NOT NULL,
			room_id INTEGER NOT NULL,
			start_time INTEGER NOT NULL,
			end_time INTEGER,
			danmaku_count INTEGER DEFAULT 0,
			gift_value REAL DEFAULT 0,
			sc_value REAL DEFAULT 0,
			guard_count INTEGER DEFAULT 0,
			stats_json TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS dynamic_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			uid INTEGER NOT NULL,
			dynamic_id TEXT NOT NULL UNIQUE,
			dynamic_type TEXT,
			content TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS kv_store (
			key TEXT PRIMARY KEY,
			value TEXT,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE INDEX IF NOT EXISTS idx_live_sessions_uid ON live_sessions(uid);
		CREATE INDEX IF NOT EXISTS idx_dynamic_records_uid ON dynamic_records(uid);
	`)
	return err
}

// Close 关闭数据库
func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}

// LiveSession 直播场次记录
type LiveSession struct {
	ID           int64
	UID          int64
	RoomID       int64
	StartTime    int64
	EndTime      int64
	DanmakuCount int
	GiftValue    float64
	SCValue      float64
	GuardCount   int
	StatsJSON    string
}

// SaveLiveSession 保存直播场次
func (s *SQLiteStorage) SaveLiveSession(session *LiveSession) error {
	result, err := s.db.Exec(`
		INSERT INTO live_sessions (uid, room_id, start_time, end_time, danmaku_count, gift_value, sc_value, guard_count, stats_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, session.UID, session.RoomID, session.StartTime, session.EndTime, session.DanmakuCount, session.GiftValue, session.SCValue, session.GuardCount, session.StatsJSON)
	if err != nil {
		return err
	}

	id, _ := result.LastInsertId()
	session.ID = id
	return nil
}

// GetLiveSessionsByUID 获取用户的直播场次记录
func (s *SQLiteStorage) GetLiveSessionsByUID(uid int64, limit int) ([]*LiveSession, error) {
	rows, err := s.db.Query(`
		SELECT id, uid, room_id, start_time, end_time, danmaku_count, gift_value, sc_value, guard_count, stats_json
		FROM live_sessions
		WHERE uid = ?
		ORDER BY start_time DESC
		LIMIT ?
	`, uid, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*LiveSession
	for rows.Next() {
		s := &LiveSession{}
		if err := rows.Scan(&s.ID, &s.UID, &s.RoomID, &s.StartTime, &s.EndTime, &s.DanmakuCount, &s.GiftValue, &s.SCValue, &s.GuardCount, &s.StatsJSON); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sessions, nil
}

// SaveDynamicRecord 保存动态记录
func (s *SQLiteStorage) SaveDynamicRecord(uid int64, dynamicID, dynamicType, content string) error {
	_, err := s.db.Exec(`
		INSERT OR IGNORE INTO dynamic_records (uid, dynamic_id, dynamic_type, content)
		VALUES (?, ?, ?, ?)
	`, uid, dynamicID, dynamicType, content)
	return err
}

// HasDynamic 检查动态是否已存在
func (s *SQLiteStorage) HasDynamic(dynamicID string) (bool, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM dynamic_records WHERE dynamic_id = ?`, dynamicID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// SetKV 设置键值
func (s *SQLiteStorage) SetKV(key, value string) error {
	_, err := s.db.Exec(`
		INSERT OR REPLACE INTO kv_store (key, value, updated_at)
		VALUES (?, ?, ?)
	`, key, value, time.Now())
	return err
}

// GetKV 获取键值，found 表示是否存在
func (s *SQLiteStorage) GetKV(key string) (value string, found bool, err error) {
	err = s.db.QueryRow(`SELECT value FROM kv_store WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

// SetKVJSON 设置 JSON 键值
func (s *SQLiteStorage) SetKVJSON(key string, v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.SetKV(key, string(data))
}

// GetKVJSON 获取 JSON 键值
func (s *SQLiteStorage) GetKVJSON(key string, v interface{}) (bool, error) {
	value, found, err := s.GetKV(key)
	if err != nil {
		return false, err
	}
	if !found {
		return false, nil
	}
	return true, json.Unmarshal([]byte(value), v)
}
