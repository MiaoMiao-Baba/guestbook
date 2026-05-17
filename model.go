package main

import "time"

type Item struct {
	ID          int64        `json:"id"`
	Content     string       `json:"content"`
	RoomID      string       `json:"room_id"`
	UserName    string       `json:"user_name"`
	UserAvatar  string       `json:"user_avatar"`
	ExpiresAt   *time.Time   `json:"expires_at"`
	CreatedAt   time.Time    `json:"created_at"`
	Attachments []Attachment `json:"attachments,omitempty"`
}

type Attachment struct {
	ID       int64  `json:"id"`
	ItemID   int64  `json:"item_id"`
	FileName string `json:"file_name"`
	FilePath string `json:"file_path"`
	FileSize int64  `json:"file_size"`
	MimeType string `json:"mime_type"`
}

type ItemResponse struct {
	ID          int64              `json:"id"`
	Content     string             `json:"content"`
	RoomID      string             `json:"room_id"`
	UserName    string             `json:"user_name"`
	UserAvatar  string             `json:"user_avatar"`
	CreatedAt   time.Time          `json:"created_at"`
	ExpiresAt   *time.Time         `json:"expires_at,omitempty"`
	Attachments []Attachment       `json:"attachments,omitempty"`
	ExpiresIn   string             `json:"expires_in"`
	TimeAgo     string             `json:"time_ago"`
}

type ExpireRequest struct {
	Time string `json:"time"`
}

type UploadResponse struct {
	Item ItemResponse `json:"item"`
}
