package job

import (
	"errors"
	"net/http"
	"strconv"
	"time"
	"worker-controller/pkg/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	jobService Service
}

func NewHandler(jobService Service) *Handler {
	return &Handler{
		jobService: jobService,
	}
}

// CreateJob godoc
// @Summary Create job
// @Description Create a background job with type single or datasource.
// @Tags jobs
// @Accept json
// @Produce json
// @Param request body CreateJobRequest true "Create job payload"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security BearerAuth
// @Router /jobs [post]
func (h *Handler) CreateJob(c *gin.Context) {
	var req CreateJobRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return
	}

	res, err := h.jobService.CreateJob(c.Request.Context(), &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Job created", res)
}

// GetAllJobs godoc
// @Summary List jobs
// @Description List jobs with optional filters and pagination.
// @Tags jobs
// @Accept json
// @Produce json
// @Param status query string false "Job status"
// @Param runner query string false "Runner name"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security BearerAuth
// @Router /jobs [get]
func (h *Handler) GetAllJobs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	jobs, total, err := h.jobService.GetAllJobs(c.Request.Context(), JobFilter{
		Status: c.Query("status"),
		Runner: c.Query("runner"),
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Jobs retrieved", gin.H{"items": jobs, "total": total})
}

// GetJob godoc
// @Summary Get job detail
// @Description Get one job by id including queue summary.
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "Job ID"
// @Success 200 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security BearerAuth
// @Router /jobs/{id} [get]
func (h *Handler) GetJob(c *gin.Context) {
	id := c.Param("id")
	job, summary, err := h.jobService.GetJob(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Job not found")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Job retrieved", gin.H{"job": job, "queue_summary": summary})
}

// RetryJob godoc
// @Summary Retry job
// @Description Retry a job by creating and publishing a new queue item.
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "Job ID"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Security BearerAuth
// @Router /jobs/{id}/retry [post]
func (h *Handler) RetryJob(c *gin.Context) {
	id := c.Param("id")
	res, err := h.jobService.RetryJob(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Job not found")
			return
		}

		switch err.Error() {
		case "only datasource job can be retried", "job is not in failed status", "cannot retry job with existing queues":
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
			return
		}

		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Job retried", res)
}

// GetAllQueues godoc
// @Summary List job queues
// @Description List queue items with optional filters and pagination.
// @Tags jobs
// @Accept json
// @Produce json
// @Param status query string false "Queue status"
// @Param job_id query string false "Job ID"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security BearerAuth
// @Router /jobs/queues [get]
func (h *Handler) GetAllQueues(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	queues, total, err := h.jobService.GetAllQueues(c.Request.Context(), QueueFilter{
		Status: c.Query("status"),
		JobID:  c.Query("job_id"),
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Queues retrieved", gin.H{"items": queues, "total": total})
}

// GetQueueSummaryByFilter godoc
// @Summary Get queue summary
// @Description Get queue summary with optional filters.
// @Tags jobs
// @Accept json
// @Produce json
// @Param job_id query string false "Job ID"
// @Param from query string false "Start time (RFC3339)"
// @Param to query string false "End time (RFC3339)"
// @Param last_hours query int false "Last N hours (used when from is not provided)"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security BearerAuth
// @Router /jobs/queues/summary [get]
func (h *Handler) GetQueueSummaryByFilter(c *gin.Context) {
	var filter QueueSummaryFilter
	filter.JobID = c.Query("job_id")

	fromStr := c.Query("from")
	if fromStr != "" {
		from, err := time.Parse(time.RFC3339, fromStr)
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "from must be RFC3339 datetime")
			return
		}
		filter.From = &from
	}

	toStr := c.Query("to")
	if toStr != "" {
		to, err := time.Parse(time.RFC3339, toStr)
		if err != nil {
			utils.ErrorResponse(c, http.StatusBadRequest, "to must be RFC3339 datetime")
			return
		}
		filter.To = &to
	}

	if filter.From == nil {
		if lastHoursStr := c.Query("last_hours"); lastHoursStr != "" {
			lastHours, err := strconv.Atoi(lastHoursStr)
			if err != nil || lastHours <= 0 {
				utils.ErrorResponse(c, http.StatusBadRequest, "last_hours must be a positive integer")
				return
			}
			from := time.Now().UTC().Add(-time.Duration(lastHours) * time.Hour)
			filter.From = &from
		}
	}

	summary, err := h.jobService.GetQueueSummaryByFilter(c.Request.Context(), filter)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Queue summary retrieved", summary)
}

// GetQueue godoc
// @Summary Get queue detail
// @Description Get one queue item by id.
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "Queue ID"
// @Success 200 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Security BearerAuth
// @Router /jobs/queues/{id} [get]
func (h *Handler) GetQueue(c *gin.Context) {
	id := c.Param("id")
	queue, err := h.jobService.GetQueue(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ErrorResponse(c, http.StatusNotFound, "Queue not found")
			return
		}
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Queue retrieved", queue)
}

// RetryQueue godoc
// @Summary Retry failed queues
// @Description Retry failed queue items by filter.
// @Tags jobs
// @Accept json
// @Produce json
// @Param request body RetryQueueRequest true "Retry queue payload"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Security BearerAuth
// @Router /jobs/queues/retry [post]
func (h *Handler) RetryQueue(c *gin.Context) {
	var req RetryQueueRequest
	if err := utils.BindJSON(c, &req); err != nil {
		return
	}

	res, err := h.jobService.RetryQueue(c.Request.Context(), &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Queues retried", res)
}

// RetryQueueByID godoc
// @Summary Retry failed queue by id
// @Description Retry a single failed queue item by queue id.
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "Queue ID"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 409 {object} utils.Response
// @Security BearerAuth
// @Router /jobs/queues/{id}/retry [post]
func (h *Handler) RetryQueueByID(c *gin.Context) {
	id := c.Param("id")
	queueID, err := h.jobService.RetryQueueByID(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "queue is not in failed status" {
			utils.ErrorResponse(c, http.StatusConflict, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Queue retried", gin.H{"queue_id": queueID})
}
