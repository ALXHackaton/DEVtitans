package services

import (
	"kuriftu/models"
	"strings"
)

type ClassifierService struct{}

func NewClassifierService() *ClassifierService {
	return &ClassifierService{}
}

func (c *ClassifierService) ClassifyComplaint(description string) (models.IssueType, models.Severity) {
	desc := strings.ToLower(description)

	// Issue type classification
	var issueType models.IssueType
	if strings.Contains(desc, "water") || strings.Contains(desc, "shower") || strings.Contains(desc, "pipe") {
		issueType = models.IssuePlumbing
	} else if strings.Contains(desc, "ac") || strings.Contains(desc, "electric") || strings.Contains(desc, "power") {
		issueType = models.IssueElectrical
	} else if strings.Contains(desc, "smell") || strings.Contains(desc, "dirty") || strings.Contains(desc, "clean") {
		issueType = models.IssueHygiene
	} else {
		issueType = models.IssueHygiene // default
	}

	// Severity classification
	var severity models.Severity
	if strings.Contains(desc, "not working") || strings.Contains(desc, "broken") {
		severity = models.SeverityHigh
	} else if strings.Contains(desc, "slow") || strings.Contains(desc, "weak") {
		severity = models.SeverityMedium
	} else {
		severity = models.SeverityLow
	}

	return issueType, severity
}