package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	var err error
	db, err = sql.Open("sqlite", "./habits.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := migrate(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/api/users", usersHandler)
	mux.HandleFunc("/api/users/", userByIDHandler)
	mux.HandleFunc("/api/habits", habitsHandler)
	mux.HandleFunc("/api/habits/", habitByIDHandler)
	mux.HandleFunc("/api/completions", completionsHandler)
	mux.HandleFunc("/api/completions/", completionByIDHandler)
	mux.HandleFunc("/api/today", todayHandler)
	mux.HandleFunc("/api/history", historyHandler)

	mux.Handle("/", http.FileServer(http.Dir("./static")))

	log.Printf("Listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, corsMiddleware(mux)))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-User-ID")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func migrate() error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			avatar_color TEXT NOT NULL DEFAULT '#6366f1',
			created_at TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS habits (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			days TEXT NOT NULL DEFAULT 'daily',
			color TEXT NOT NULL DEFAULT '#6366f1',
			created_at TEXT NOT NULL,
			FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
		);
		CREATE TABLE IF NOT EXISTS completions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			habit_id INTEGER NOT NULL,
			date TEXT NOT NULL,
			completed_at TEXT NOT NULL,
			UNIQUE(habit_id, date),
			FOREIGN KEY(habit_id) REFERENCES habits(id) ON DELETE CASCADE
		);
	`)
	return err
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func parseBody(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func userIDFromRequest(r *http.Request) (int64, bool) {
	h := r.Header.Get("X-User-ID")
	if h == "" {
		h = r.URL.Query().Get("user_id")
	}
	id, err := strconv.ParseInt(h, 10, 64)
	return id, err == nil && id > 0
}

// --- Users ---

type User struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	AvatarColor string `json:"avatar_color"`
	CreatedAt   string `json:"created_at"`
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query(`SELECT id, name, avatar_color, created_at FROM users ORDER BY name`)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		defer rows.Close()
		users := []User{}
		for rows.Next() {
			var u User
			rows.Scan(&u.ID, &u.Name, &u.AvatarColor, &u.CreatedAt)
			users = append(users, u)
		}
		writeJSON(w, 200, users)

	case http.MethodPost:
		var u User
		if err := parseBody(r, &u); err != nil || u.Name == "" {
			writeJSON(w, 400, map[string]string{"error": "name required"})
			return
		}
		if u.AvatarColor == "" {
			u.AvatarColor = "#6366f1"
		}
		now := time.Now().UTC().Format(time.RFC3339)
		res, err := db.Exec(`INSERT INTO users (name, avatar_color, created_at) VALUES (?,?,?)`, u.Name, u.AvatarColor, now)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		u.ID, _ = res.LastInsertId()
		u.CreatedAt = now
		writeJSON(w, 201, u)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func userByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid id"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		var u User
		err := db.QueryRow(`SELECT id, name, avatar_color, created_at FROM users WHERE id=?`, id).
			Scan(&u.ID, &u.Name, &u.AvatarColor, &u.CreatedAt)
		if err == sql.ErrNoRows {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, 200, u)
	case http.MethodDelete:
		db.Exec(`DELETE FROM users WHERE id=?`, id)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// --- Habits ---

type Habit struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Name      string `json:"name"`
	Days      string `json:"days"`
	Color     string `json:"color"`
	CreatedAt string `json:"created_at"`
}

func habitsHandler(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDFromRequest(r)
	if !ok {
		writeJSON(w, 401, map[string]string{"error": "X-User-ID required"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query(`SELECT id, user_id, name, days, color, created_at FROM habits WHERE user_id=? ORDER BY created_at`, uid)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		defer rows.Close()
		habits := []Habit{}
		for rows.Next() {
			var h Habit
			rows.Scan(&h.ID, &h.UserID, &h.Name, &h.Days, &h.Color, &h.CreatedAt)
			habits = append(habits, h)
		}
		writeJSON(w, 200, habits)

	case http.MethodPost:
		var h Habit
		if err := parseBody(r, &h); err != nil || h.Name == "" {
			writeJSON(w, 400, map[string]string{"error": "name required"})
			return
		}
		if h.Days == "" {
			h.Days = "daily"
		}
		if h.Color == "" {
			h.Color = "#6366f1"
		}
		now := time.Now().UTC().Format(time.RFC3339)
		res, err := db.Exec(`INSERT INTO habits (user_id, name, days, color, created_at) VALUES (?,?,?,?,?)`, uid, h.Name, h.Days, h.Color, now)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		h.ID, _ = res.LastInsertId()
		h.UserID = uid
		h.CreatedAt = now
		writeJSON(w, 201, h)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func habitByIDHandler(w http.ResponseWriter, r *http.Request) {
	uid, ok := userIDFromRequest(r)
	if !ok {
		writeJSON(w, 401, map[string]string{"error": "X-User-ID required"})
		return
	}
	idStr := strings.TrimPrefix(r.URL.Path, "/api/habits/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid id"})
		return
	}
	switch r.Method {
	case http.MethodPut:
		var h Habit
		if err := parseBody(r, &h); err != nil || h.Name == "" {
			writeJSON(w, 400, map[string]string{"error": "name required"})
			return
		}
		if h.Color == "" {
			h.Color = "#6366f1"
		}
		_, err := db.Exec(`UPDATE habits SET name=?, days=?, color=? WHERE id=? AND user_id=?`, h.Name, h.Days, h.Color, id, uid)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		h.ID = id
		h.UserID = uid
		writeJSON(w, 200, h)

	case http.MethodDelete:
		db.Exec(`DELETE FROM habits WHERE id=? AND user_id=?`, id, uid)
		w.WriteHeader(http.StatusNoContent)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// --- Completions ---

type Completion struct {
	ID          int64  `json:"id"`
	HabitID     int64  `json:"habit_id"`
	Date        string `json:"date"`
	CompletedAt string `json:"completed_at"`
}

func completionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var c Completion
	if err := parseBody(r, &c); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid body"})
		return
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if c.Date == "" {
		c.Date = time.Now().UTC().Format("2006-01-02")
	}
	res, err := db.Exec(
		`INSERT INTO completions (habit_id, date, completed_at) VALUES (?,?,?) ON CONFLICT(habit_id, date) DO NOTHING`,
		c.HabitID, c.Date, now,
	)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	c.ID, _ = res.LastInsertId()
	c.CompletedAt = now
	writeJSON(w, 201, c)
}

func completionByIDHandler(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/completions/"), "/")
	if r.Method != http.MethodDelete || len(parts) < 2 {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	habitID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid habit_id"})
		return
	}
	date := parts[1]
	db.Exec(`DELETE FROM completions WHERE habit_id=? AND date=?`, habitID, date)
	w.WriteHeader(http.StatusNoContent)
}

// --- Today ---

type TodayHabit struct {
	Habit
	Done bool `json:"done"`
}

func todayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	uid, ok := userIDFromRequest(r)
	if !ok {
		writeJSON(w, 401, map[string]string{"error": "X-User-ID required"})
		return
	}
	today := time.Now().UTC().Format("2006-01-02")
	weekday := strings.ToLower(time.Now().UTC().Weekday().String()[:3])

	rows, err := db.Query(`SELECT id, user_id, name, days, color, created_at FROM habits WHERE user_id=? ORDER BY created_at`, uid)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()
	var habits []Habit
	for rows.Next() {
		var h Habit
		rows.Scan(&h.ID, &h.UserID, &h.Name, &h.Days, &h.Color, &h.CreatedAt)
		habits = append(habits, h)
	}

	doneSet := map[int64]bool{}
	crows, err := db.Query(`
		SELECT c.habit_id FROM completions c
		JOIN habits h ON h.id = c.habit_id
		WHERE c.date=? AND h.user_id=?`, today, uid)
	if err == nil {
		defer crows.Close()
		for crows.Next() {
			var hid int64
			crows.Scan(&hid)
			doneSet[hid] = true
		}
	}

	result := []TodayHabit{}
	for _, h := range habits {
		if !habitAppliesToday(h.Days, weekday) {
			continue
		}
		result = append(result, TodayHabit{Habit: h, Done: doneSet[h.ID]})
	}
	writeJSON(w, 200, result)
}

func habitAppliesToday(days, weekday string) bool {
	if days == "daily" {
		return true
	}
	for _, d := range strings.Split(days, ",") {
		if strings.TrimSpace(d) == weekday {
			return true
		}
	}
	return false
}

// --- History ---

type HistoryEntry struct {
	Date        string  `json:"date"`
	Total       int     `json:"total"`
	Done        int     `json:"done"`
	Completions []int64 `json:"completions"`
}

func historyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	uid, ok := userIDFromRequest(r)
	if !ok {
		writeJSON(w, 401, map[string]string{"error": "X-User-ID required"})
		return
	}

	rows, err := db.Query(`
		SELECT c.date, c.habit_id
		FROM completions c
		JOIN habits h ON h.id = c.habit_id
		WHERE c.date >= date('now', '-30 days') AND h.user_id=?
		ORDER BY c.date DESC`, uid)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	byDate := map[string][]int64{}
	for rows.Next() {
		var date string
		var hid int64
		rows.Scan(&date, &hid)
		byDate[date] = append(byDate[date], hid)
	}

	habits := []Habit{}
	hrows, _ := db.Query(`SELECT id, user_id, name, days, color, created_at FROM habits WHERE user_id=?`, uid)
	if hrows != nil {
		defer hrows.Close()
		for hrows.Next() {
			var h Habit
			hrows.Scan(&h.ID, &h.UserID, &h.Name, &h.Days, &h.Color, &h.CreatedAt)
			habits = append(habits, h)
		}
	}

	entries := []HistoryEntry{}
	for i := 0; i < 30; i++ {
		d := time.Now().UTC().AddDate(0, 0, -i)
		date := d.Format("2006-01-02")
		weekday := strings.ToLower(d.Weekday().String()[:3])
		total := 0
		for _, h := range habits {
			if habitAppliesToday(h.Days, weekday) {
				total++
			}
		}
		entries = append(entries, HistoryEntry{
			Date:        date,
			Total:       total,
			Done:        len(byDate[date]),
			Completions: byDate[date],
		})
	}
	writeJSON(w, 200, entries)
}
