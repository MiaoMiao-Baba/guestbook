package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

var WebDir = "web"

var MaxRooms = 20
var MaxItemsPerRoom = 200

func main() {
	flagRoom := flag.Int("room", 0, "最大房间数")
	flagMsg := flag.Int("msg", 0, "每房间最大消息数")
	flag.Parse()

	if v := os.Getenv("MAX_ROOMS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			MaxRooms = n
		}
	}
	if v := os.Getenv("MAX_ITEMS_PER_ROOM"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			MaxItemsPerRoom = n
		}
	}
	if *flagRoom > 0 {
		MaxRooms = *flagRoom
	}
	if *flagMsg > 0 {
		MaxItemsPerRoom = *flagMsg
	}

	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}
	FilesDir = filepath.Join(dataDir, "files")
	dbPath := filepath.Join(dataDir, "share.db")

	log.Printf("限制: 最多%d个房间, 每房间最多%d条消息", MaxRooms, MaxItemsPerRoom)

	if err := InitDB(dbPath); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer db.Close()

	go func() {
		cleanupExpired()
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			cleanupExpired()
		}
	}()

	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(filepath.Join(WebDir, "static")))))

	mux.HandleFunc("POST /api/items", handleUpload)
	mux.HandleFunc("GET /api/items", handleItems)
	mux.HandleFunc("GET /api/rooms", handleRooms)
	mux.HandleFunc("GET /api/limits", handleLimits)
	mux.HandleFunc("PATCH /api/rooms", handleRenameRoom)
	mux.HandleFunc("PATCH /api/items/{id}/expire", handleExpire)
	mux.HandleFunc("DELETE /api/items/{id}", handleDelete)
	mux.HandleFunc("GET /file/{path...}", handleFile)

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(WebDir, "templates", "index.html"))
	})

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("留言簿已启动 http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

func cleanupExpired() {
	paths, err := DeleteExpired()
	if err != nil {
		log.Printf("清理错误: %v", err)
		return
	}
	for _, p := range paths {
		fullPath := filepath.Join(FilesDir, p)
		os.Remove(fullPath)
	}
	if len(paths) > 0 {
		log.Printf("已清理 %d 个过期条目", len(paths))
	}
}
