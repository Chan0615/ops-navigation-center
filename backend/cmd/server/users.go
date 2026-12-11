package main

import (
	"database/sql"
	"errors"
	"net/http"
	"time"
)

func (a *App) listUsers(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	rows, err := a.db.Query("SELECT id, username, display_name, role, created_at FROM users ORDER BY id")
	if err != nil {
		writeError(w, 500, err)
		return
	}
	defer rows.Close()
	type userItem struct {
		ID          int64     `json:"id"`
		Username    string    `json:"username"`
		DisplayName string    `json:"display_name"`
		Role        string    `json:"role"`
		CreatedAt   time.Time `json:"created_at"`
	}
	result := []userItem{}
	for rows.Next() {
		var u userItem
		if err = rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.CreatedAt); err != nil {
			writeError(w, 500, err)
			return
		}
		result = append(result, u)
	}
	writeJSON(w, 200, result)
}

func (a *App) updateUserRole(w http.ResponseWriter, r *http.Request) {
	_, selfName, role, err := a.currentUserWithRole(r)
	if err != nil {
		writeError(w, 401, err)
		return
	}
	if role != "admin" {
		writeError(w, 403, errors.New("需要管理员权限"))
		return
	}
	id, ok := pathID(r)
	if !ok {
		return
	}
	var input struct {
		Role string `json:"role"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.Role != "admin" && input.Role != "member" {
		writeError(w, 400, errors.New("角色只能是 admin 或 member"))
		return
	}
	var targetName string
	err = a.db.QueryRow("SELECT username FROM users WHERE id = ?", id).Scan(&targetName)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, 404, errors.New("用户不存在"))
		return
	}
	if err != nil {
		writeError(w, 500, err)
		return
	}
	if targetName == selfName {
		writeError(w, 400, errors.New("不能修改自己的角色"))
		return
	}
	if _, err = a.db.Exec("UPDATE users SET role = ? WHERE id = ?", input.Role, id); err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, map[string]any{"id": id, "role": input.Role})
}
