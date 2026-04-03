package models

import (
	"time"
)

type RiskLevel string

const (
	RiskLow    RiskLevel = "LOW"
	RiskMedium RiskLevel = "MEDIUM"
	RiskHigh   RiskLevel = "HIGH"
)

type IssueType string

const (
	IssuePlumbing   IssueType = "plumbing"
	IssueElectrical IssueType = "electrical"
	IssueHygiene    IssueType = "hygiene"
)

type Severity string

const (
	SeverityLow    Severity = "low"
	SeverityMedium Severity = "medium"
	SeverityHigh   Severity = "high"
)

type Room struct {
	ID         int       `json:"id" db:"id"`
	RoomNumber string    `json:"room_number" db:"room_number"`
	RiskLevel  RiskLevel `json:"risk_level" db:"risk_level"`
	RiskScore  float64   `json:"risk_score" db:"risk_score"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

type Complaint struct {
	ID          int       `json:"id" db:"id"`
	RoomID      int       `json:"room_id" db:"room_id"`
	Description string    `json:"description" db:"description"`
	IssueType   IssueType `json:"issue_type" db:"issue_type"`
	Severity    Severity  `json:"severity" db:"severity"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type RoomMetrics struct {
	RoomID           int       `json:"room_id" db:"room_id"`
	IssuesLast7Days  int       `json:"issues_last_7_days" db:"issues_last_7_days"`
	AvgSeverity      float64   `json:"avg_severity" db:"avg_severity"`
	LastIssueTime    time.Time `json:"last_issue_time" db:"last_issue_time"`
	TotalIssues      int       `json:"total_issues" db:"total_issues"`
}

type ComplaintRequest struct {
	RoomID      int    `json:"room_id" binding:"required"`
	Description string `json:"description" binding:"required"`
}