package handlers

import (
	"kuriftu/models"
	"kuriftu/repository"
	"kuriftu/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	complaintService *services.ComplaintService
	repo             *repository.Repository
}

func NewHandler(complaintService *services.ComplaintService, repo *repository.Repository) *Handler {
	return &Handler{
		complaintService: complaintService,
		repo:             repo,
	}
}

func (h *Handler) SubmitComplaint(c *gin.Context) {
	var req models.ComplaintRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	complaint, err := h.complaintService.ProcessComplaint(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, complaint)
}

func (h *Handler) GetRooms(c *gin.Context) {
	rooms, err := h.repo.GetRooms()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rooms)
}

func (h *Handler) GetRoom(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID"})
		return
	}

	room, err := h.repo.GetRoomByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Room not found"})
		return
	}

	c.JSON(http.StatusOK, room)
}

func (h *Handler) GetRoomMetrics(c *gin.Context) {
	idStr := c.Param("room_id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid room ID"})
		return
	}

	metrics, err := h.repo.GetRoomMetrics(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Metrics not found"})
		return
	}

	c.JSON(http.StatusOK, metrics)
}