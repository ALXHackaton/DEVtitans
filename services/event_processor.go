package services

import (
	"kuriftu/models"
	"kuriftu/repository"
	"time"
)

type EventProcessorService struct {
	repo *repository.Repository
}

func NewEventProcessorService(repo *repository.Repository) *EventProcessorService {
	return &EventProcessorService{repo: repo}
}

func (e *EventProcessorService) ProcessComplaint(roomID int) error {
	// Get complaints from last 7 days
	complaints, err := e.repo.GetComplaintsLast7Days(roomID)
	if err != nil {
		return err
	}

	issuesLast7Days := len(complaints)

	// Calculate average severity
	totalSeverity := 0.0
	for _, c := range complaints {
		switch c.Severity {
		case models.SeverityLow:
			totalSeverity += 1.0
		case models.SeverityMedium:
			totalSeverity += 2.0
		case models.SeverityHigh:
			totalSeverity += 3.0
		}
	}
	avgSeverity := 0.0
	if issuesLast7Days > 0 {
		avgSeverity = totalSeverity / float64(issuesLast7Days)
	}

	// Get current metrics to update total_issues
	currentMetrics, err := e.repo.GetRoomMetrics(roomID)
	totalIssues := 1 // at least this one
	if err == nil {
		totalIssues = currentMetrics.TotalIssues + 1
	}

	// Update metrics
	metrics := &models.RoomMetrics{
		RoomID:           roomID,
		IssuesLast7Days:  issuesLast7Days,
		AvgSeverity:      avgSeverity,
		LastIssueTime:    time.Now(),
		TotalIssues:      totalIssues,
	}

	return e.repo.UpdateRoomMetrics(metrics)
}