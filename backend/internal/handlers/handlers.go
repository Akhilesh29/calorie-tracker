package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	DB       *sql.DB
	Postgres bool
}

type Entry struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Calories int    `json:"calories"`
	EatenOn  string `json:"eatenOn"`
}

type CreateEntryRequest struct {
	Name     string `json:"name"`
	Calories int    `json:"calories"`
	EatenOn  string `json:"eatenOn"`
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) ListEntries(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().UTC().Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		http.Error(w, `{"error":"invalid date, use YYYY-MM-DD"}`, http.StatusBadRequest)
		return
	}
	var q string
	if h.Postgres {
		q = `SELECT id, name, calories, eaten_on::text FROM entries WHERE eaten_on = $1::date ORDER BY id DESC`
	} else {
		q = `SELECT id, name, calories, eaten_on FROM entries WHERE eaten_on = ? ORDER BY id DESC`
	}
	rows, err := h.DB.QueryContext(r.Context(), q, date)
	if err != nil {
		http.Error(w, `{"error":"database error"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var list []Entry
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.Name, &e.Calories, &e.EatenOn); err != nil {
			http.Error(w, `{"error":"database error"}`, http.StatusInternalServerError)
			return
		}
		list = append(list, e)
	}
	if list == nil {
		list = []Entry{}
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(list)
}

func (h *Handler) CreateEntry(w http.ResponseWriter, r *http.Request) {
	var req CreateEntryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
		return
	}
	if req.Name == "" || len(req.Name) > 500 {
		http.Error(w, `{"error":"name required (max 500 chars)"}`, http.StatusBadRequest)
		return
	}
	if req.Calories < 0 {
		http.Error(w, `{"error":"calories must be >= 0"}`, http.StatusBadRequest)
		return
	}
	date := req.EatenOn
	if date == "" {
		date = time.Now().UTC().Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		http.Error(w, `{"error":"invalid eatenOn, use YYYY-MM-DD"}`, http.StatusBadRequest)
		return
	}
	var q string
	if h.Postgres {
		q = `INSERT INTO entries (name, calories, eaten_on) VALUES ($1, $2, $3::date) RETURNING id`
	} else {
		q = `INSERT INTO entries (name, calories, eaten_on) VALUES (?, ?, ?) RETURNING id`
	}
	var id int64
	err := h.DB.QueryRowContext(r.Context(), q, req.Name, req.Calories, date).Scan(&id)
	if err != nil {
		http.Error(w, `{"error":"could not save entry"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(Entry{ID: id, Name: req.Name, Calories: req.Calories, EatenOn: date})
}

func (h *Handler) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id < 1 {
		http.Error(w, `{"error":"invalid id"}`, http.StatusBadRequest)
		return
	}
	var q string
	if h.Postgres {
		q = `DELETE FROM entries WHERE id = $1`
	} else {
		q = `DELETE FROM entries WHERE id = ?`
	}
	res, err := h.DB.ExecContext(r.Context(), q, id)
	if err != nil {
		http.Error(w, `{"error":"database error"}`, http.StatusInternalServerError)
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DayTotal(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().UTC().Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		http.Error(w, `{"error":"invalid date"}`, http.StatusBadRequest)
		return
	}
	var q string
	if h.Postgres {
		q = `SELECT COALESCE(SUM(calories), 0)::int, COUNT(*)::int FROM entries WHERE eaten_on = $1::date`
	} else {
		q = `SELECT COALESCE(SUM(calories), 0), COUNT(*) FROM entries WHERE eaten_on = ?`
	}
	var total int
	var count int
	err := h.DB.QueryRowContext(r.Context(), q, date).Scan(&total, &count)
	if err != nil {
		http.Error(w, `{"error":"database error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"date":    date,
		"total":   total,
		"entries": count,
	})
}
