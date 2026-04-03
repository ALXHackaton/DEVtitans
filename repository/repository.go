package repository

import (
	"database/sql"
	"fmt"
	"kuriftu/models"
	"log"
)

type Repository struct {
	DB *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) CreateTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS rooms (id INTEGER PRIMARY KEY, room_number TEXT UNIQUE NOT NULL, risk_level TEXT DEFAULT 'LOW', risk_score REAL DEFAULT 0.0, updated_at DATETIME DEFAULT CURRENT_TIMESTAMP)`,
		`CREATE TABLE IF NOT EXISTS complaints (id INTEGER PRIMARY KEY AUTOINCREMENT, room_id INTEGER, description TEXT NOT NULL, issue_type TEXT, severity TEXT, created_at DATETIME DEFAULT CURRENT_TIMESTAMP, FOREIGN KEY (room_id) REFERENCES rooms(id))`,
		`CREATE TABLE IF NOT EXISTS room_metrics (room_id INTEGER PRIMARY KEY, issues_last_7_days INTEGER DEFAULT 0, avg_severity REAL DEFAULT 0.0, last_issue_time DATETIME, total_issues INTEGER DEFAULT 0, FOREIGN KEY (room_id) REFERENCES rooms(id))`,
	}

	for _, query := range queries {
		_, err := r.DB.Exec(query)
		if err != nil {
			return err
		}
	}
	log.Println("Tables created successfully")
	return nil
}

func (r *Repository) InsertComplaint(complaint *models.Complaint) (int, error) {
	query := `INSERT INTO complaints (room_id, description, issue_type, severity) VALUES (?, ?, ?, ?)`
	result, err := r.DB.Exec(query, complaint.RoomID, complaint.Description, complaint.IssueType, complaint.Severity)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	return int(id), err
}

func (r *Repository) GetRooms() ([]models.Room, error) {
	query := `SELECT id, room_number, risk_level, risk_score, updated_at FROM rooms`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []models.Room
	for rows.Next() {
		var room models.Room
		err := rows.Scan(&room.ID, &room.RoomNumber, &room.RiskLevel, &room.RiskScore, &room.UpdatedAt)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}
	return rooms, nil
}

func (r *Repository) GetRoomByID(id int) (*models.Room, error) {
	query := `SELECT id, room_number, risk_level, risk_score, updated_at FROM rooms WHERE id = ?`
	var room models.Room
	err := r.DB.QueryRow(query, id).Scan(&room.ID, &room.RoomNumber, &room.RiskLevel, &room.RiskScore, &room.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &room, nil
}

func (r *Repository) GetRoomMetrics(roomID int) (*models.RoomMetrics, error) {
	query := `SELECT room_id, issues_last_7_days, avg_severity, last_issue_time, total_issues FROM room_metrics WHERE room_id = ?`
	var metrics models.RoomMetrics
	err := r.DB.QueryRow(query, roomID).Scan(&metrics.RoomID, &metrics.IssuesLast7Days, &metrics.AvgSeverity, &metrics.LastIssueTime, &metrics.TotalIssues)
	if err != nil {
		return nil, err
	}
	return &metrics, nil
}

func (r *Repository) UpdateRoomMetrics(metrics *models.RoomMetrics) error {
	query := `INSERT OR REPLACE INTO room_metrics (room_id, issues_last_7_days, avg_severity, last_issue_time, total_issues)
	          VALUES (?, ?, ?, ?, ?)`
	_, err := r.DB.Exec(query, metrics.RoomID, metrics.IssuesLast7Days, metrics.AvgSeverity, metrics.LastIssueTime, metrics.TotalIssues)
	return err
}

func (r *Repository) UpdateRoomRisk(roomID int, riskLevel models.RiskLevel, riskScore float64) error {
	query := `UPDATE rooms SET risk_level = ?, risk_score = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := r.DB.Exec(query, riskLevel, riskScore, roomID)
	return err
}

func (r *Repository) GetComplaintsLast7Days(roomID int) ([]models.Complaint, error) {
	query := `SELECT id, room_id, description, issue_type, severity, created_at FROM complaints
	          WHERE room_id = ? AND created_at >= datetime('now', '-7 days')`
	rows, err := r.DB.Query(query, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var complaints []models.Complaint
	for rows.Next() {
		var complaint models.Complaint
		err := rows.Scan(&complaint.ID, &complaint.RoomID, &complaint.Description, &complaint.IssueType, &complaint.Severity, &complaint.CreatedAt)
		if err != nil {
			return nil, err
		}
		complaints = append(complaints, complaint)
	}
	return complaints, nil
}

func (r *Repository) EnsureRoomExists(roomID int) error {
	query := `INSERT OR IGNORE INTO rooms (id, room_number) VALUES (?, ?)`
	roomNumber := fmt.Sprintf("Room %d", roomID)
	_, err := r.DB.Exec(query, roomID, roomNumber)
	return err
}