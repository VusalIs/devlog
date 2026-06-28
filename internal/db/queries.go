package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

type Entry struct {
	ID        string
	Date      string
	Project   string
	Company   string
	Role      string
	Trigger   string
	Commits   []string
	Note      string
	CreatedAt time.Time
}

type Measurement struct {
	ID          int64
	EntryID     string
	Project     string
	What        string
	BeforeValue string
	AfterValue  string
	Improvement string
	Method      string
	Estimated   bool
	Open        bool
	CreatedAt   time.Time
	ClosedAt    *time.Time
}

type Ticket struct {
	ID       int64
	EntryID  string
	TicketID string
	Title    string
	URL      string
}

type Bullet struct {
	ID        int64
	Project   string
	Company   string
	Period    string
	Format    string
	Content   string
	CreatedAt time.Time
}

func InsertEntry(db *sql.DB, e Entry) error {
	commits, err := json.Marshal(e.Commits)
	if err != nil {
		return err
	}
	_, err = db.Exec(
		`INSERT INTO entries (id, date, project, company, role, trigger, commits, note) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.Date, e.Project, e.Company, e.Role, e.Trigger, string(commits), e.Note,
	)
	return err
}

func InsertTicket(db *sql.DB, t Ticket) error {
	_, err := db.Exec(
		`INSERT INTO tickets (entry_id, ticket_id, title, url) VALUES (?, ?, ?, ?)`,
		t.EntryID, t.TicketID, t.Title, t.URL,
	)
	return err
}

func InsertMeasurement(db *sql.DB, m Measurement) error {
	_, err := db.Exec(
		`INSERT INTO measurements (entry_id, project, what, before_value, method, open) VALUES (?, ?, ?, ?, ?, ?)`,
		m.EntryID, m.Project, m.What, m.BeforeValue, m.Method, m.Open,
	)
	return err
}

func InsertBullet(db *sql.DB, b Bullet) error {
	_, err := db.Exec(
		`INSERT INTO bullets (project, company, period, format, content) VALUES (?, ?, ?, ?, ?)`,
		b.Project, b.Company, b.Period, b.Format, b.Content,
	)
	return err
}

func ListEntries(db *sql.DB, project, company string, days int, from, to, search string) ([]Entry, error) {
	query := `SELECT id, date, project, company, role, trigger, commits, note, created_at FROM entries WHERE 1=1`
	var args []any

	if project != "" {
		query += " AND project = ?"
		args = append(args, project)
	}
	if company != "" {
		query += " AND company = ?"
		args = append(args, company)
	}
	if days > 0 {
		query += " AND date >= date('now', ?)"
		args = append(args, fmt.Sprintf("-%d days", days))
	}
	if from != "" {
		query += " AND date >= ?"
		args = append(args, from)
	}
	if to != "" {
		query += " AND date <= ?"
		args = append(args, to)
	}
	if search != "" {
		query += " AND (note LIKE ? OR commits LIKE ?)"
		args = append(args, "%"+search+"%", "%"+search+"%")
	}
	query += " ORDER BY date DESC, created_at DESC"

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEntries(rows)
}

func GetEntry(db *sql.DB, id string) (*Entry, error) {
	row := db.QueryRow(
		`SELECT id, date, project, company, role, trigger, commits, note, created_at FROM entries WHERE id = ?`, id,
	)
	var e Entry
	var commitsJSON string
	var createdAt string
	if err := row.Scan(&e.ID, &e.Date, &e.Project, &e.Company, &e.Role, &e.Trigger, &commitsJSON, &e.Note, &createdAt); err != nil {
		return nil, err
	}
	json.Unmarshal([]byte(commitsJSON), &e.Commits)
	e.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
	return &e, nil
}

func UpdateEntryNote(db *sql.DB, id, note string) error {
	_, err := db.Exec(`UPDATE entries SET note = ? WHERE id = ?`, note, id)
	return err
}

func DeleteEntry(db *sql.DB, id string) error {
	_, err := db.Exec(`DELETE FROM entries WHERE id = ?`, id)
	return err
}

func DeleteEntriesByProject(db *sql.DB, project string) error {
	_, err := db.Exec(`DELETE FROM entries WHERE project = ?`, project)
	return err
}

func CountEntriesByProject(db *sql.DB, project string) (int, error) {
	var count int
	err := db.QueryRow(`SELECT COUNT(*) FROM entries WHERE project = ?`, project).Scan(&count)
	return count, err
}

func ListTicketsByEntry(db *sql.DB, entryID string) ([]Ticket, error) {
	rows, err := db.Query(`SELECT id, entry_id, ticket_id, title, url FROM tickets WHERE entry_id = ?`, entryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tickets []Ticket
	for rows.Next() {
		var t Ticket
		rows.Scan(&t.ID, &t.EntryID, &t.TicketID, &t.Title, &t.URL)
		tickets = append(tickets, t)
	}
	return tickets, nil
}

func ListOpenMeasurements(db *sql.DB, project string) ([]Measurement, error) {
	query := `SELECT id, COALESCE(entry_id,''), project, what, COALESCE(before_value,''), COALESCE(after_value,''), COALESCE(improvement,''), COALESCE(method,''), estimated, open, created_at FROM measurements WHERE open = 1`
	var args []any
	if project != "" {
		query += " AND project = ?"
		args = append(args, project)
	}
	query += " ORDER BY created_at DESC"
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMeasurements(rows)
}

func ListAllMeasurements(db *sql.DB, project string) ([]Measurement, error) {
	query := `SELECT id, COALESCE(entry_id,''), project, what, COALESCE(before_value,''), COALESCE(after_value,''), COALESCE(improvement,''), COALESCE(method,''), estimated, open, created_at FROM measurements WHERE 1=1`
	var args []any
	if project != "" {
		query += " AND project = ?"
		args = append(args, project)
	}
	query += " ORDER BY open DESC, created_at DESC"
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanMeasurements(rows)
}

func CloseMeasurement(db *sql.DB, id int64, afterValue, improvement string) error {
	_, err := db.Exec(
		`UPDATE measurements SET after_value = ?, improvement = ?, open = 0, closed_at = CURRENT_TIMESTAMP WHERE id = ?`,
		afterValue, improvement, id,
	)
	return err
}

func ListBullets(db *sql.DB, project string) ([]Bullet, error) {
	rows, err := db.Query(
		`SELECT id, project, COALESCE(company,''), COALESCE(period,''), format, content, created_at FROM bullets WHERE project = ? ORDER BY created_at DESC`,
		project,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var bullets []Bullet
	for rows.Next() {
		var b Bullet
		var createdAt string
		rows.Scan(&b.ID, &b.Project, &b.Company, &b.Period, &b.Format, &b.Content, &createdAt)
		b.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		bullets = append(bullets, b)
	}
	return bullets, nil
}

func CountEntriesInPeriod(db *sql.DB, project, company, since string) (int, error) {
	query := `SELECT COUNT(*) FROM entries WHERE 1=1`
	var args []any
	if project != "" {
		query += " AND project = ?"
		args = append(args, project)
	}
	if company != "" {
		query += " AND company = ?"
		args = append(args, company)
	}
	if since != "" {
		query += " AND date >= ?"
		args = append(args, since)
	}
	var count int
	err := db.QueryRow(query, args...).Scan(&count)
	return count, err
}

func ListEntriesByProjectInPeriod(db *sql.DB, project, since string) ([]Entry, error) {
	query := `SELECT id, date, project, company, role, trigger, commits, note, created_at FROM entries WHERE project = ?`
	args := []any{project}
	if since != "" {
		query += " AND date >= ?"
		args = append(args, since)
	}
	query += " ORDER BY date DESC"
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEntries(rows)
}

func scanEntries(rows *sql.Rows) ([]Entry, error) {
	var entries []Entry
	for rows.Next() {
		var e Entry
		var commitsJSON string
		var createdAt string
		if err := rows.Scan(&e.ID, &e.Date, &e.Project, &e.Company, &e.Role, &e.Trigger, &commitsJSON, &e.Note, &createdAt); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(commitsJSON), &e.Commits)
		e.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		entries = append(entries, e)
	}
	return entries, nil
}

func scanMeasurements(rows *sql.Rows) ([]Measurement, error) {
	var measurements []Measurement
	for rows.Next() {
		var m Measurement
		var createdAt string
		rows.Scan(&m.ID, &m.EntryID, &m.Project, &m.What, &m.BeforeValue, &m.AfterValue, &m.Improvement, &m.Method, &m.Estimated, &m.Open, &createdAt)
		m.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		measurements = append(measurements, m)
	}
	return measurements, nil
}
