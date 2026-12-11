package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
)

type System struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	URL         string    `json:"url"`
	IconURL     string    `json:"icon_url"`
	CoverURL    string    `json:"cover_url"`
	Description string    `json:"description"`
	OwnerName   string    `json:"owner_name"`
	GroupName   string    `json:"group_name"`
	CategoryID  *int64    `json:"category_id"`
	Visibility  string    `json:"visibility"`
	Status      string    `json:"status"`
	IsFavorite  bool      `json:"is_favorite"`
	Tags        []string  `json:"tags"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SystemInput struct {
	Name        string   `json:"name"`
	URL         string   `json:"url"`
	IconURL     string   `json:"icon_url"`
	CoverURL    string   `json:"cover_url"`
	Description string   `json:"description"`
	OwnerName   string   `json:"owner_name"`
	GroupName   string   `json:"group_name"`
	Status      string   `json:"status"`
	Visibility  string   `json:"visibility"`
	Tags        []string `json:"tags"`
}

func (a *App) listSystems(w http.ResponseWriter, r *http.Request) {
	userID, name, role, err := a.currentUserWithRole(r)
	if err != nil {
		writeError(w, 401, err)
		return
	}
	query := `SELECT s.id,s.name,s.url,s.icon_url,s.cover_url,s.description,s.owner_name,COALESCE(c.name,'未分组') AS group_name,s.category_id,s.visibility,s.status,s.created_at,s.updated_at,EXISTS(SELECT 1 FROM favorites f WHERE f.system_id=s.id AND f.user_id=?) AS is_favorite FROM systems s LEFT JOIN categories c ON c.id = s.category_id WHERE s.deleted_at IS NULL`
	args := []any{userID}
	if role != "admin" {
		query += " AND (s.visibility = 'public' OR s.owner_name = ?)"
		args = append(args, name)
	}
	if search := strings.TrimSpace(r.URL.Query().Get("search")); search != "" {
		query += " AND (s.name LIKE ? OR s.description LIKE ? OR s.owner_name LIKE ? OR c.name LIKE ?)"
		value := "%" + search + "%"
		args = append(args, value, value, value, value)
	}
	if group := r.URL.Query().Get("group"); group != "" {
		query += " AND c.name=?"
		args = append(args, group)
	}
	query += " ORDER BY is_favorite DESC, c.sort_order, c.name, s.sort_order DESC, s.name"
	rows, err := a.db.Query(query, args...)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	defer rows.Close()
	systems := []System{}
	for rows.Next() {
		var item System
		if err = rows.Scan(&item.ID, &item.Name, &item.URL, &item.IconURL, &item.CoverURL, &item.Description, &item.OwnerName, &item.GroupName, &item.CategoryID, &item.Visibility, &item.Status, &item.CreatedAt, &item.UpdatedAt, &item.IsFavorite); err != nil {
			writeError(w, 500, err)
			return
		}
		item.Tags = a.systemTags(item.ID)
		systems = append(systems, item)
	}
	writeJSON(w, 200, systems)
}

func (a *App) createSystem(w http.ResponseWriter, r *http.Request) {
	_, name, role, err := a.currentUserWithRole(r)
	if err != nil {
		writeError(w, 401, err)
		return
	}
	var input SystemInput
	if !readJSON(w, r, &input) || input.Name == "" || input.URL == "" {
		return
	}
	owner := strings.TrimSpace(input.OwnerName)
	visibility := input.Visibility
	if role != "admin" {
		owner = name
		visibility = "private"
	} else {
		if owner == "" {
			owner = name
		}
		if visibility == "" {
			visibility = "private"
		}
	}
	categoryID, err := a.categoryID(input.GroupName)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	result, err := a.db.Exec(`INSERT INTO systems (name,url,icon_url,cover_url,description,owner_name,category_id,visibility,status) VALUES (?,?,?,?,?,?,?,?,?)`, input.Name, input.URL, input.IconURL, input.CoverURL, input.Description, owner, categoryID, visibility, defaultValue(input.Status, "active"))
	if err != nil {
		writeError(w, 500, err)
		return
	}
	id, _ := result.LastInsertId()
	a.replaceTags(id, input.Tags)
	writeJSON(w, 201, map[string]any{"id": id})
}

func (a *App) updateSystem(w http.ResponseWriter, r *http.Request) {
	_, name, role, err := a.currentUserWithRole(r)
	if err != nil {
		writeError(w, 401, err)
		return
	}
	id, ok := pathID(r)
	if !ok {
		return
	}
	var input SystemInput
	if !readJSON(w, r, &input) {
		return
	}
	owner := strings.TrimSpace(input.OwnerName)
	visibility := input.Visibility
	if role != "admin" {
		var storedOwner, storedVis string
		err = a.db.QueryRow("SELECT owner_name, visibility FROM systems WHERE id = ? AND deleted_at IS NULL", id).Scan(&storedOwner, &storedVis)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, errors.New("系统不存在"))
			return
		}
		if err != nil {
			writeError(w, 500, err)
			return
		}
		if storedOwner != name {
			writeError(w, 403, errors.New("只能维护自己负责的系统"))
			return
		}
		owner = storedOwner
		visibility = storedVis
	} else {
		if owner == "" {
			owner = name
		}
		if visibility == "" {
			visibility = "private"
		}
	}
	categoryID, err := a.categoryID(input.GroupName)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	_, err = a.db.Exec(`UPDATE systems SET name=?,url=?,icon_url=?,cover_url=?,description=?,owner_name=?,category_id=?,visibility=?,status=?,updated_at=NOW() WHERE id=? AND deleted_at IS NULL`, input.Name, input.URL, input.IconURL, input.CoverURL, input.Description, owner, categoryID, visibility, input.Status, id)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	a.replaceTags(id, input.Tags)
	writeJSON(w, 200, map[string]any{"id": id})
}

func (a *App) deleteSystem(w http.ResponseWriter, r *http.Request) {
	_, name, role, err := a.currentUserWithRole(r)
	if err != nil {
		writeError(w, 401, err)
		return
	}
	id, ok := pathID(r)
	if !ok {
		return
	}
	if role != "admin" {
		var owner string
		err = a.db.QueryRow("SELECT owner_name FROM systems WHERE id = ? AND deleted_at IS NULL", id).Scan(&owner)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, errors.New("系统不存在"))
			return
		}
		if err != nil {
			writeError(w, 500, err)
			return
		}
		if owner != name {
			writeError(w, 403, errors.New("只能删除自己负责的系统"))
			return
		}
	}
	_, err = a.db.Exec("UPDATE systems SET deleted_at=NOW() WHERE id=?", id)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	w.WriteHeader(204)
}

func (a *App) favorite(w http.ResponseWriter, r *http.Request) {
	user, _, err := a.currentUser(r)
	id, ok := pathID(r)
	if err != nil || !ok {
		writeError(w, 401, errors.New("authentication required"))
		return
	}
	_, err = a.db.Exec("INSERT IGNORE INTO favorites (user_id,system_id) VALUES (?,?)", user, id)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	w.WriteHeader(204)
}

func (a *App) unfavorite(w http.ResponseWriter, r *http.Request) {
	user, _, err := a.currentUser(r)
	id, ok := pathID(r)
	if err != nil || !ok {
		writeError(w, 401, errors.New("authentication required"))
		return
	}
	_, err = a.db.Exec("DELETE FROM favorites WHERE user_id=? AND system_id=?", user, id)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	w.WriteHeader(204)
}

func (a *App) home(w http.ResponseWriter, r *http.Request) { a.listSystems(w, r) }

// categoryID 按名称查找分组，不存在则自动创建并放到最后
func (a *App) categoryID(name string) (*int64, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	var id int64
	err := a.db.QueryRow("SELECT id FROM categories WHERE name = ? AND deleted_at IS NULL", name).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		var maxSort int
		_ = a.db.QueryRow("SELECT COALESCE(MAX(sort_order), 0) FROM categories").Scan(&maxSort)
		result, createErr := a.db.Exec("INSERT INTO categories (name, sort_order) VALUES (?, ?)", name, maxSort+10)
		if createErr != nil {
			return nil, createErr
		}
		id, _ = result.LastInsertId()
		err = nil
	}
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (a *App) systemTags(id int64) []string {
	rows, err := a.db.Query("SELECT t.name FROM tags t JOIN system_tags st ON st.tag_id=t.id WHERE st.system_id=? ORDER BY t.name", id)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var name string
		rows.Scan(&name)
		result = append(result, name)
	}
	return result
}

func (a *App) replaceTags(systemID int64, tags []string) {
	a.db.Exec("DELETE FROM system_tags WHERE system_id=?", systemID)
	for _, name := range tags {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		var tagID int64
		err := a.db.QueryRow("SELECT id FROM tags WHERE name=?", name).Scan(&tagID)
		if errors.Is(err, sql.ErrNoRows) {
			res, e := a.db.Exec("INSERT INTO tags(name) VALUES(?)", name)
			if e != nil {
				continue
			}
			tagID, _ = res.LastInsertId()
		}
		a.db.Exec("INSERT IGNORE INTO system_tags(system_id,tag_id) VALUES(?,?)", systemID, tagID)
	}
}
