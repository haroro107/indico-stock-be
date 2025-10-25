package handlers

import (
	"indico-be/internal/models"
	"indico-be/internal/services"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

type JobHandler struct {
	settlementService *services.SettlementService
	fileBasePath      string
}

func NewJobHandler(settlementService *services.SettlementService, fileBasePath string) *JobHandler {
	return &JobHandler{
		settlementService: settlementService,
		fileBasePath:      fileBasePath,
	}
}

func (h *JobHandler) CreateSettlementJob(c *gin.Context) {
	var req models.CreateSettlementJobRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.settlementService.CreateSettlementJob(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, response)
}

func (h *JobHandler) GetJob(c *gin.Context) {
	jobID := c.Param("id")

	job, err := h.settlementService.GetJob(jobID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, job)
}

func (h *JobHandler) CancelJob(c *gin.Context) {
	jobID := c.Param("id")

	err := h.settlementService.CancelJob(jobID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Job cancellation requested"})
}

func (h *JobHandler) DownloadFile(c *gin.Context) {
	jobID := c.Param("job_id")

	// Validate job exists and is completed
	job, err := h.settlementService.GetJob(jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	if job.Status != "COMPLETED" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Job not completed yet"})
		return
	}

	// Serve the file
	filePath := filepath.Join(h.fileBasePath, jobID+".csv")
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", "attachment; filename=settlement_"+jobID+".csv")
	c.Header("Content-Type", "application/octet-stream")
	c.File(filePath)
}
