package services

import (
	"kuriftu/models"
	"kuriftu/repository"
)

type ComplaintService struct {
	repo              *repository.Repository
	classifier        *ClassifierService
	eventProcessor    *EventProcessorService
	predictionEngine  *PredictionEngineService
}

func NewComplaintService(repo *repository.Repository) *ComplaintService {
	return &ComplaintService{
		repo:             repo,
		classifier:       NewClassifierService(),
		eventProcessor:   NewEventProcessorService(repo),
		predictionEngine: NewPredictionEngineService(repo),
	}
}

func (c *ComplaintService) ProcessComplaint(req *models.ComplaintRequest) (*models.Complaint, error) {
	// Ensure room exists
	err := c.repo.EnsureRoomExists(req.RoomID)
	if err != nil {
		return nil, err
	}

	// Classify
	issueType, severity := c.classifier.ClassifyComplaint(req.Description)

	// Create complaint
	complaint := &models.Complaint{
		RoomID:      req.RoomID,
		Description: req.Description,
		IssueType:   issueType,
		Severity:    severity,
	}

	// Save complaint
	id, err := c.repo.InsertComplaint(complaint)
	if err != nil {
		return nil, err
	}
	complaint.ID = id

	// Process event
	err = c.eventProcessor.ProcessComplaint(req.RoomID)
	if err != nil {
		return nil, err
	}

	// Predict risk
	err = c.predictionEngine.PredictRisk(req.RoomID)
	if err != nil {
		return nil, err
	}

	return complaint, nil
}