package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func InitDB(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	var err error
	db, err = sql.Open("sqlite", path)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	db.SetMaxOpenConns(1)

	_, err = db.Exec(`PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON;`)
	if err != nil {
		return fmt.Errorf("pragma: %w", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS items (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			content    TEXT DEFAULT '',
			room_id    TEXT DEFAULT '',
			expires_at TEXT,
			created_at TEXT DEFAULT (datetime('now','localtime'))
		);
		CREATE TABLE IF NOT EXISTS attachments (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			item_id   INTEGER NOT NULL,
			file_name TEXT NOT NULL,
			file_path TEXT NOT NULL,
			file_size INTEGER DEFAULT 0,
			mime_type TEXT DEFAULT '',
			FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE
		);
		CREATE INDEX IF NOT EXISTS idx_attachments_item ON attachments(item_id);
		CREATE INDEX IF NOT EXISTS idx_items_created ON items(room_id, id DESC);
		CREATE INDEX IF NOT EXISTS idx_items_expires ON items(expires_at);
	`)
	if err != nil {
		return fmt.Errorf("create tables: %w", err)
	}

	db.Exec(`ALTER TABLE items ADD COLUMN user_name TEXT DEFAULT ''`)
	db.Exec(`ALTER TABLE items ADD COLUMN user_avatar TEXT DEFAULT ''`)
	db.Exec(`ALTER TABLE items ADD COLUMN room_id TEXT DEFAULT ''`)
	db.Exec(`UPDATE items SET room_id = '1001' WHERE room_id = ''`)

	return nil
}

func CreateItem(item *Item) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var expiresVal interface{}
	if item.ExpiresAt != nil {
		expiresVal = item.ExpiresAt.Format("2006-01-02 15:04:05")
	}

	result, err := tx.Exec(
		"INSERT INTO items (content, room_id, user_name, user_avatar, expires_at) VALUES (?, ?, ?, ?, ?)",
		item.Content, item.RoomID, item.UserName, item.UserAvatar, expiresVal,
	)
	if err != nil {
		return err
	}

	itemID, _ := result.LastInsertId()
	item.ID = itemID
	item.CreatedAt = time.Now()

	for i := range item.Attachments {
		a := &item.Attachments[i]
		result, err := tx.Exec(
			"INSERT INTO attachments (item_id, file_name, file_path, file_size, mime_type) VALUES (?, ?, ?, ?, ?)",
			itemID, a.FileName, a.FilePath, a.FileSize, a.MimeType,
		)
		if err != nil {
			return err
		}
		a.ItemID = itemID
		a.ID, _ = result.LastInsertId()
	}

	return tx.Commit()
}

func GetItems(roomID string, beforeID int64, limit int) ([]Item, error) {
	var rows *sql.Rows
	var err error

	if beforeID > 0 {
		rows, err = db.Query(
			`SELECT id, content, room_id, user_name, user_avatar, expires_at, created_at FROM items 
			 WHERE (expires_at IS NULL OR expires_at > datetime('now','localtime'))
			 AND room_id = ? AND id < ? ORDER BY id DESC LIMIT ?`,
			roomID, beforeID, limit,
		)
	} else {
		rows, err = db.Query(
			`SELECT id, content, room_id, user_name, user_avatar, expires_at, created_at FROM items 
			 WHERE (expires_at IS NULL OR expires_at > datetime('now','localtime'))
			 AND room_id = ? ORDER BY id DESC LIMIT ?`,
			roomID, limit,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items, ids := scanItems(rows)
	if len(ids) == 0 {
		return items, nil
	}

	attMap, err := getAttachmentsMap(ids)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Attachments = attMap[items[i].ID]
	}
	return items, nil
}

func GetNewItems(roomID string, afterID int64) ([]Item, error) {
	rows, err := db.Query(
		`SELECT id, content, room_id, user_name, user_avatar, expires_at, created_at FROM items 
		 WHERE id > ? AND room_id = ? AND (expires_at IS NULL OR expires_at > datetime('now','localtime'))
		 ORDER BY id ASC`,
		afterID, roomID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items, ids := scanItems(rows)
	if len(ids) == 0 {
		return items, nil
	}

	attMap, err := getAttachmentsMap(ids)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Attachments = attMap[items[i].ID]
	}
	return items, nil
}

func scanItems(rows *sql.Rows) ([]Item, []int64) {
	var items []Item
	var ids []int64
	for rows.Next() {
		var item Item
		var expiresStr sql.NullString
		var createdAtStr string
		if err := rows.Scan(&item.ID, &item.Content, &item.RoomID, &item.UserName, &item.UserAvatar, &expiresStr, &createdAtStr); err != nil {
			break
		}
		item.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", createdAtStr, time.Local)
		if expiresStr.Valid {
			t, _ := time.ParseInLocation("2006-01-02 15:04:05", expiresStr.String, time.Local)
			item.ExpiresAt = &t
		}
		items = append(items, item)
		ids = append(ids, item.ID)
	}
	return items, ids
}

func getAttachmentsMap(itemIDs []int64) (map[int64][]Attachment, error) {
	if len(itemIDs) == 0 {
		return nil, nil
	}

	placeholders := make([]string, len(itemIDs))
	args := make([]interface{}, len(itemIDs))
	for i, id := range itemIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := "SELECT id, item_id, file_name, file_path, file_size, mime_type FROM attachments WHERE item_id IN (" + strings.Join(placeholders, ",") + ")"
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int64][]Attachment)
	for rows.Next() {
		var att Attachment
		if err := rows.Scan(&att.ID, &att.ItemID, &att.FileName, &att.FilePath, &att.FileSize, &att.MimeType); err != nil {
			return nil, err
		}
		result[att.ItemID] = append(result[att.ItemID], att)
	}
	return result, nil
}

func GetItem(id int64) (*Item, error) {
	var item Item
	var expiresStr sql.NullString
	var createdAtStr string
	err := db.QueryRow(
		"SELECT id, content, room_id, user_name, user_avatar, expires_at, created_at FROM items WHERE id = ?", id,
	).Scan(&item.ID, &item.Content, &item.RoomID, &item.UserName, &item.UserAvatar, &expiresStr, &createdAtStr)
	if err != nil {
		return nil, err
	}
	item.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", createdAtStr, time.Local)
	if expiresStr.Valid {
		t, _ := time.ParseInLocation("2006-01-02 15:04:05", expiresStr.String, time.Local)
		item.ExpiresAt = &t
	}

	attRows, err := db.Query(
		"SELECT id, file_name, file_path, file_size, mime_type FROM attachments WHERE item_id = ?", id,
	)
	if err != nil {
		return nil, err
	}
	defer attRows.Close()
	for attRows.Next() {
		var att Attachment
		att.ItemID = id
		attRows.Scan(&att.ID, &att.FileName, &att.FilePath, &att.FileSize, &att.MimeType)
		item.Attachments = append(item.Attachments, att)
	}
	return &item, nil
}

func UpdateExpiration(itemID int64, expiresAt *time.Time) error {
	if expiresAt != nil {
		_, err := db.Exec("UPDATE items SET expires_at = ? WHERE id = ?",
			expiresAt.Format("2006-01-02 15:04:05"), itemID)
		return err
	}
	_, err := db.Exec("UPDATE items SET expires_at = NULL WHERE id = ?", itemID)
	return err
}

func DeleteItem(id int64) error {
	_, err := db.Exec("DELETE FROM items WHERE id = ?", id)
	return err
}

func GetRooms() ([]string, error) {
	rows, err := db.Query(
		`SELECT DISTINCT room_id FROM items WHERE (expires_at IS NULL OR expires_at > datetime('now','localtime')) AND room_id != ''`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []string
	for rows.Next() {
		var r string
		rows.Scan(&r)
		rooms = append(rooms, r)
	}
	return rooms, nil
}

func CountRoomItems(roomID string) (int, error) {
	var count int
	err := db.QueryRow(
		`SELECT COUNT(*) FROM items WHERE room_id = ? AND (expires_at IS NULL OR expires_at > datetime('now','localtime'))`,
		roomID,
	).Scan(&count)
	return count, err
}

func RenameRoom(oldID, newID string) error {
	_, err := db.Exec(`UPDATE items SET room_id = ? WHERE room_id = ?`, newID, oldID)
	return err
}

func DeleteExpired() ([]string, error) {
	rows, err := db.Query(
		`SELECT a.file_path FROM attachments a 
		 JOIN items i ON a.item_id = i.id 
		 WHERE i.expires_at IS NOT NULL AND i.expires_at <= datetime('now','localtime')`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var paths []string
	for rows.Next() {
		var p string
		rows.Scan(&p)
		paths = append(paths, p)
	}

	_, err = db.Exec(
		`DELETE FROM items WHERE expires_at IS NOT NULL AND expires_at <= datetime('now','localtime')`,
	)
	if err != nil {
		return paths, err
	}

	return paths, nil
}
