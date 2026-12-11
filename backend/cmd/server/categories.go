package main

import "net/http"

func (a *App) categories(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query("SELECT id,name FROM categories WHERE deleted_at IS NULL ORDER BY sort_order,name")
	if err != nil {
		writeError(w, 500, err)
		return
	}
	defer rows.Close()
	var result []map[string]any
	for rows.Next() {
		var id int64
		var name string
		rows.Scan(&id, &name)
		result = append(result, map[string]any{"id": id, "name": name})
	}
	writeJSON(w, 200, result)
}

func (a *App) groups(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query("SELECT name FROM categories WHERE deleted_at IS NULL ORDER BY sort_order, name")
	if err != nil {
		writeError(w, 500, err)
		return
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var name string
		rows.Scan(&name)
		result = append(result, name)
	}
	writeJSON(w, 200, result)
}

func (a *App) tags(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.Query("SELECT id,name FROM tags ORDER BY name")
	if err != nil {
		writeError(w, 500, err)
		return
	}
	defer rows.Close()
	var result []map[string]any
	for rows.Next() {
		var id int64
		var name string
		rows.Scan(&id, &name)
		result = append(result, map[string]any{"id": id, "name": name})
	}
	writeJSON(w, 200, result)
}
