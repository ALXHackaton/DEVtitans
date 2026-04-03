package services

import (
	"kuriftu/models"
	"kuriftu/repository"
)

type PredictionEngineService struct {
	repo *repository.Repository
}

func NewPredictionEngineService(repo *repository.Repository) *PredictionEngineService {
	return &PredictionEngineService{repo: repo}
}

func (p *PredictionEngineService) PredictRisk(roomID int) error {
	metrics, err := p.repo.GetRoomMetrics(roomID)
	if err != nil {
		return err
	}

	var riskLevel models.RiskLevel
	var riskScore float64

	if metrics.IssuesLast7Days > 2 && metrics.AvgSeverity >= 2.5 { // avg severity high is ~3.0, medium ~2.0
		riskLevel = models.RiskHigh
		riskScore = 0.9
	} else if metrics.IssuesLast7Days > 1 {
		riskLevel = models.RiskMedium
		riskScore = 0.5
	} else {
		riskLevel = models.RiskLow
		riskScore = 0.2
	}

	return p.repo.UpdateRoomRisk(roomID, riskLevel, riskScore)
}