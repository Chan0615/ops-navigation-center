package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *App) uploadIcon(w http.ResponseWriter, r *http.Request) {
	if _, _, err := a.currentUser(r); err != nil {
		writeError(w, 401, err)
		return
	}
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeError(w, 400, errors.New("上传失败，请重试"))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, 400, errors.New("缺少 file 字段"))
		return
	}
	defer file.Close()
	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico":
	default:
		writeError(w, 400, errors.New("仅支持 png/jpg/jpeg/gif/webp/svg/ico 格式"))
		return
	}
	name := fmt.Sprintf("icon-%d%s", time.Now().UnixNano(), ext)
	dst, err := os.Create(filepath.Join(a.uploadDir, name))
	if err != nil {
		writeError(w, 500, err)
		return
	}
	defer dst.Close()
	if _, err = io.Copy(dst, file); err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, map[string]string{"url": "/uploads/" + name})
}
