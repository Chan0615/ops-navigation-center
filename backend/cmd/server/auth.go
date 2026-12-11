package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

var ldapClient = &http.Client{Timeout: 10 * time.Second}

// ensureUser 按用户名查用户，不存在则自动创建（普通用户）
func (a *App) ensureUser(username string) (int64, string, error) {
	var id int64
	var role string
	err := a.db.QueryRow("SELECT id, role FROM users WHERE username = ?", username).Scan(&id, &role)
	if errors.Is(err, sql.ErrNoRows) {
		result, createErr := a.db.Exec("INSERT INTO users (username, display_name, role) VALUES (?, ?, 'member')", username, username)
		if createErr != nil {
			return 0, "", createErr
		}
		id, _ = result.LastInsertId()
		role = "member"
		err = nil
	}
	return id, role, err
}

func (a *App) currentUser(r *http.Request) (int64, string, error) {
	name := r.Header.Get("X-User-Name")
	if name == "" {
		name = a.config.Auth.DevUser
	}
	if name == "" {
		return 0, "", errors.New("authentication required")
	}
	id, _, err := a.ensureUser(name)
	return id, name, err
}

func (a *App) currentUserWithRole(r *http.Request) (int64, string, string, error) {
	name := r.Header.Get("X-User-Name")
	if name == "" {
		name = a.config.Auth.DevUser
	}
	if name == "" {
		return 0, "", "", errors.New("authentication required")
	}
	id, role, err := a.ensureUser(name)
	return id, name, role, err
}

func (a *App) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	_, _, role, err := a.currentUserWithRole(r)
	if err != nil {
		writeError(w, 401, err)
		return false
	}
	if role != "admin" {
		writeError(w, 403, errors.New("需要管理员权限"))
		return false
	}
	return true
}

func (a *App) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *App) me(w http.ResponseWriter, r *http.Request) {
	id, name, role, err := a.currentUserWithRole(r)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "username": name, "role": role})
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &input) || strings.TrimSpace(input.Username) == "" || input.Password == "" {
		return
	}

	payload, _ := json.Marshal(map[string]string{
		"username": input.Username,
		"password": input.Password,
		"ouname":   "dobest",
	})
	ldapURL := strings.TrimRight(a.config.LDAP, "/") + "/login-new"
	response, err := ldapClient.Post(ldapURL, "application/json", strings.NewReader(string(payload)))
	if err != nil {
		writeError(w, http.StatusBadGateway, fmt.Errorf("LDAP service unavailable: %w", err))
		return
	}
	defer response.Body.Close()

	var result map[string]any
	if err = json.NewDecoder(response.Body).Decode(&result); err != nil {
		writeError(w, http.StatusBadGateway, errors.New("LDAP 服务返回异常，请稍后重试"))
		return
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 || !ldapSuccess(result) {
		msg, _ := result["msg"].(string)
		if strings.TrimSpace(msg) == "" {
			msg = "用户名或密码错误"
		}
		writeError(w, http.StatusUnauthorized, errors.New(strings.TrimSpace(msg)))
		return
	}

	username := input.Username
	if value := ldapFirst(result, "username"); value != "" {
		username = value
	}
	_, role, err := a.ensureUser(username)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": username, "display_name": username, "role": role})
}

func ldapSuccess(result map[string]any) bool {
	switch value := result["success"].(type) {
	case bool:
		return value
	case string:
		return strings.EqualFold(value, "true") || value == "1"
	case float64:
		return value != 0
	default:
		return false
	}
}

func ldapFirst(result map[string]any, key string) string {
	switch value := result[key].(type) {
	case []any:
		if len(value) > 0 {
			if first, ok := value[0].(string); ok {
				return strings.TrimSpace(first)
			}
		}
	case []string:
		if len(value) > 0 {
			return strings.TrimSpace(value[0])
		}
	case string:
		return strings.TrimSpace(value)
	}
	return ""
}
