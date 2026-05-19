package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	MaxUploadSize = 100 << 20
	ItemsPerPage  = 20
)

var FilesDir = "data/files"

func handleUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(MaxUploadSize); err != nil {
		http.Error(w, "请求过大", http.StatusRequestEntityTooLarge)
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	roomID := strings.TrimSpace(r.FormValue("room_id"))
	userName := strings.TrimSpace(r.FormValue("user_name"))
	userAvatar := strings.TrimSpace(r.FormValue("user_avatar"))
	files := r.MultipartForm.File["files"]

	if content == "" && len(files) == 0 {
		http.Error(w, "内容为空", http.StatusBadRequest)
		return
	}

	count, err := CountRoomItems(roomID)
	if err != nil {
		http.Error(w, "查询失败", http.StatusInternalServerError)
		return
	}
	if count >= MaxItemsPerRoom {
		http.Error(w, fmt.Sprintf("房间已满，最多%d条消息", MaxItemsPerRoom), http.StatusForbidden)
		return
	}
	if count == 0 {
		rooms, _ := GetRooms()
		if len(rooms) >= MaxRooms {
			http.Error(w, fmt.Sprintf("房间数已达上限%d个", MaxRooms), http.StatusForbidden)
			return
		}
	}

	expiresAt := time.Now().Add(24 * time.Hour)
	item := &Item{
		Content:    content,
		RoomID:     roomID,
		UserName:   userName,
		UserAvatar: userAvatar,
		ExpiresAt:  &expiresAt,
	}

	os.MkdirAll(FilesDir, 0755)
	for _, fh := range files {
		uploadedFile, err := fh.Open()
		if err != nil {
			log.Printf("打开上传文件失败: %v", err)
			continue
		}

		id := generateID()
		safeName := sanitizeFilename(fh.Filename)
		storedName := id + "_" + safeName
		storedPath := filepath.Join(FilesDir, storedName)

		dst, err := os.Create(storedPath)
		if err != nil {
			uploadedFile.Close()
			log.Printf("创建文件失败: %v", err)
			continue
		}

		size, _ := io.Copy(dst, uploadedFile)
		dst.Close()
		uploadedFile.Close()

		mimeType := fh.Header.Get("Content-Type")
		if mimeType == "" {
			mimeType = mime.TypeByExtension(filepath.Ext(fh.Filename))
		}
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}

		item.Attachments = append(item.Attachments, Attachment{
			FileName: fh.Filename,
			FilePath: storedName,
			FileSize: size,
			MimeType: mimeType,
		})
	}

	if err := CreateItem(item); err != nil {
		http.Error(w, "保存失败", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, UploadResponse{
		Item: toItemResponse(item),
	})
}

func handleItems(w http.ResponseWriter, r *http.Request) {
	room := r.URL.Query().Get("room")
	afterStr := r.URL.Query().Get("after")
	if afterStr != "" {
		afterID, _ := strconv.ParseInt(afterStr, 10, 64)
		items, err := GetNewItems(room, afterID)
		if err != nil {
			http.Error(w, "查询失败", http.StatusInternalServerError)
			return
		}
		responses := make([]ItemResponse, 0, len(items))
		for i := range items {
			responses = append(responses, toItemResponse(&items[i]))
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"items": responses,
		})
		return
	}

	beforeStr := r.URL.Query().Get("before")
	var beforeID int64
	if beforeStr != "" {
		beforeID, _ = strconv.ParseInt(beforeStr, 10, 64)
	}

	items, err := GetItems(room, beforeID, ItemsPerPage)
	if err != nil {
		log.Printf("查询列表失败: %v", err)
		http.Error(w, "查询失败", http.StatusInternalServerError)
		return
	}

	responses := make([]ItemResponse, 0, len(items))
	for i := range items {
		responses = append(responses, toItemResponse(&items[i]))
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"items": responses,
	})
}

func handleRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := GetRooms()
	if err != nil {
		http.Error(w, "查询失败", http.StatusInternalServerError)
		return
	}
	if rooms == nil {
		rooms = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"rooms": rooms,
	})
}

func handleLimits(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"max_rooms":          MaxRooms,
		"max_items_per_room": MaxItemsPerRoom,
	})
}

func handleRenameRoom(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OldID string `json:"old_id"`
		NewID string `json:"new_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.OldID == "" || req.NewID == "" {
		http.Error(w, "参数错误", http.StatusBadRequest)
		return
	}
	if req.OldID == req.NewID {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	rooms, _ := GetRooms()
	exists := false
	for _, r := range rooms {
		if r == req.NewID { exists = true; break }
	}
	if !exists && len(rooms) >= MaxRooms {
		http.Error(w, fmt.Sprintf("房间数已达上限%d个", MaxRooms), http.StatusForbidden)
		return
	}
	if exists {
		count, _ := CountRoomItems(req.NewID)
		oldCount, _ := CountRoomItems(req.OldID)
		if count+oldCount > MaxItemsPerRoom {
			http.Error(w, fmt.Sprintf("合并后房间消息将超过%d条", MaxItemsPerRoom), http.StatusForbidden)
			return
		}
	}

	if err := RenameRoom(req.OldID, req.NewID); err != nil {
		http.Error(w, "重命名失败", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func handleExpire(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "无效ID", http.StatusBadRequest)
		return
	}

	var req ExpireRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "请求格式错误", http.StatusBadRequest)
		return
	}

	expiresAt := parseExpireTime(req.Time)

	if err := UpdateExpiration(id, expiresAt); err != nil {
		http.Error(w, "更新失败", http.StatusInternalServerError)
		return
	}

	item, err := GetItem(id)
	if err != nil {
		http.Error(w, "条目不存在", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, toItemResponse(item))
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "无效ID", http.StatusBadRequest)
		return
	}

	item, err := GetItem(id)
	if err != nil {
		http.Error(w, "条目不存在", http.StatusNotFound)
		return
	}

	if err := DeleteItem(id); err != nil {
		http.Error(w, "删除失败", http.StatusInternalServerError)
		return
	}

	for _, att := range item.Attachments {
		os.Remove(filepath.Join(FilesDir, att.FilePath))
	}

	w.WriteHeader(http.StatusNoContent)
}

func handleFile(w http.ResponseWriter, r *http.Request) {
	filename := r.PathValue("path")
	if strings.Contains(filename, "..") || strings.Contains(filename, "/") || strings.Contains(filename, "\\") {
		http.Error(w, "无效路径", http.StatusBadRequest)
		return
	}

	filePath := filepath.Join(FilesDir, filename)

	mimeType := mime.TypeByExtension(filepath.Ext(filename))
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}

	w.Header().Set("Content-Type", mimeType)
	if strings.HasPrefix(mimeType, "image/") || strings.HasPrefix(mimeType, "video/") || strings.HasPrefix(mimeType, "audio/") {
		w.Header().Set("Content-Disposition", "inline; filename=\""+filename+"\"")
	} else {
		w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
	}

	http.ServeFile(w, r, filePath)
}

func generateID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func sanitizeFilename(name string) string {
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, name)
	if len(name) > 200 {
		name = name[:200]
	}
	if name == "" || name == "." {
		name = "file"
	}
	return name
}

func parseExpireTime(timeStr string) *time.Time {
	switch timeStr {
	case "1h":
		t := time.Now().Add(1 * time.Hour)
		return &t
	case "6h":
		t := time.Now().Add(6 * time.Hour)
		return &t
	case "24h":
		t := time.Now().Add(24 * time.Hour)
		return &t
	case "7d":
		t := time.Now().Add(7 * 24 * time.Hour)
		return &t
	case "30d":
		t := time.Now().Add(30 * 24 * time.Hour)
		return &t
	case "never":
		return nil
	default:
		t := time.Now().Add(24 * time.Hour)
		return &t
	}
}

func timeAgo(t time.Time) string {
	d := time.Since(t)
	if d < time.Minute {
		return "刚刚"
	}
	if d < time.Hour {
		return fmt.Sprintf("%d分钟前", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%d小时前", int(d.Hours()))
	}
	days := int(d.Hours() / 24)
	if days < 30 {
		return fmt.Sprintf("%d天前", days)
	}
	return t.Format("2006-01-02")
}

func formatDuration(d time.Duration) string {
	if d <= 0 {
		return "已过期"
	}
	if d < time.Hour {
		m := int(d.Minutes())
		return fmt.Sprintf("%dm", m)
	}
	if d < 24*time.Hour {
		h := int(d.Hours())
		m := int(d.Minutes()) % 60
		return fmt.Sprintf("%dh%dm", h, m)
	}
	days := int(d.Hours() / 24)
	h := int(d.Hours()) % 24
	if h > 0 {
		return fmt.Sprintf("%dd%dh", days, h)
	}
	return fmt.Sprintf("%dd", days)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func toItemResponse(item *Item) ItemResponse {
	resp := ItemResponse{
		ID:          item.ID,
		Content:     item.Content,
		RoomID:      item.RoomID,
		UserName:    item.UserName,
		UserAvatar:  item.UserAvatar,
		CreatedAt:   item.CreatedAt,
		ExpiresAt:   item.ExpiresAt,
		Attachments: item.Attachments,
		TimeAgo:     timeAgo(item.CreatedAt),
	}
	if resp.Attachments == nil {
		resp.Attachments = []Attachment{}
	}
	if item.ExpiresAt != nil {
		resp.ExpiresIn = formatDuration(time.Until(*item.ExpiresAt))
	} else {
		resp.ExpiresIn = "永久"
	}
	return resp
}
