package job

import (
	"context"
	"errors"
	"worker-controller/internal/common"

	"gorm.io/gorm"
)

type Repository interface {
	CreateJob(ctx context.Context, job *Job) error
	FindSingleJobForToday(ctx context.Context, request *CreateJobRequest) (*Job, error)
	GetJobByID(ctx context.Context, id string) (*Job, error)
	ListJobs(ctx context.Context, filter JobFilter) ([]Job, int64, error)
	UpdateJobStatus(ctx context.Context, id string, status JobStatus) error

	CreateQueue(ctx context.Context, queue *JobQueue) error
	CreateQueues(ctx context.Context, queues []JobQueue) error
	GetQueueByID(ctx context.Context, id string) (*JobQueue, error)
	ListQueues(ctx context.Context, filter QueueFilter) ([]JobQueue, int64, error)
	UpdateQueuePublishStatus(ctx context.Context, id string, queue *JobQueue) error
	ListFailedQueues(ctx context.Context, jobID string) ([]JobQueue, error)
	GetQueueSummary(ctx context.Context, jobID string) (*QueueSummary, error)
	GetQueueSummaryByFilter(ctx context.Context, filter QueueSummaryFilter) (*QueueSummary, error)
}

type repository struct {
	common.BaseRepository
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{common.NewBaseRepository(db)}
}

func (r *repository) CreateJob(ctx context.Context, job *Job) error {
	return r.GetDB(ctx).Create(job).Error
}

func (r *repository) FindSingleJobForToday(ctx context.Context, request *CreateJobRequest) (*Job, error) {
	var job Job
	resolvedPriority := request.NormalizedPriority()
	resolvedTopic := request.TopicValue()
	err := r.GetDB(ctx).
		Where("type = ?", request.Type).
		Where("runner = ?", request.Runner).
		Where("priority = ?", resolvedPriority).
		Where("topic = ?", job.resolveTopic(resolvedPriority, resolvedTopic)).
		Where("DATE(created_at) = CURRENT_DATE").
		Order("created_at DESC").
		First(&job).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *repository) GetJobByID(ctx context.Context, id string) (*Job, error) {
	var job Job
	err := r.GetDB(ctx).First(&job, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (r *repository) ListJobs(ctx context.Context, filter JobFilter) ([]Job, int64, error) {
	db := r.GetDB(ctx).Model(&Job{})

	if filter.Status != "" {
		db = db.Where("status = ?", filter.Status)
	}
	if filter.Runner != "" {
		db = db.Where("runner = ?", filter.Runner)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	var jobs []Job
	err := db.Order("created_at DESC").Offset(offset).Limit(limit).Find(&jobs).Error
	if err != nil {
		return nil, 0, err
	}

	return jobs, total, nil
}

func (r *repository) UpdateJobStatus(ctx context.Context, id string, status JobStatus) error {
	return r.GetDB(ctx).Model(&Job{}).Where("id = ?", id).Update("status", status).Error
}

func (r *repository) CreateQueue(ctx context.Context, queue *JobQueue) error {
	return r.GetDB(ctx).Create(queue).Error
}

func (r *repository) CreateQueues(ctx context.Context, queues []JobQueue) error {
	if len(queues) == 0 {
		return nil
	}
	return r.GetDB(ctx).Create(&queues).Error
}

func (r *repository) GetQueueByID(ctx context.Context, id string) (*JobQueue, error) {
	var queue JobQueue
	err := r.GetDB(ctx).First(&queue, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &queue, nil
}

func (r *repository) ListQueues(ctx context.Context, filter QueueFilter) ([]JobQueue, int64, error) {
	db := r.GetDB(ctx).Model(&JobQueue{})

	if filter.Status != "" {
		db = db.Where("status = ?", filter.Status)
	}
	if filter.JobID != "" {
		db = db.Where("job_id = ?", filter.JobID)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 || limit > 200 {
		limit = 20
	}
	offset := (page - 1) * limit

	var queues []JobQueue
	err := db.Order("created_at DESC").Offset(offset).Limit(limit).Find(&queues).Error
	if err != nil {
		return nil, 0, err
	}

	return queues, total, nil
}

func (r *repository) UpdateQueuePublishStatus(ctx context.Context, id string, queue *JobQueue) error {
	updates := map[string]interface{}{
		"status":   queue.Status,
		"attempts": queue.Attempts,
	}
	if len(queue.Result) > 0 {
		updates["result"] = queue.Result
	}
	return r.GetDB(ctx).Model(&JobQueue{}).Where("id = ?", id).Updates(updates).Error
}

func (r *repository) ListFailedQueues(ctx context.Context, jobID string) ([]JobQueue, error) {
	db := r.GetDB(ctx).Where("status = ?", JobQueueStatusFailed)
	if jobID != "" {
		db = db.Where("job_id = ?", jobID)
	}

	var queues []JobQueue
	err := db.Order("created_at ASC").Find(&queues).Error
	if err != nil {
		return nil, err
	}

	return queues, nil
}

func (r *repository) GetQueueSummary(ctx context.Context, jobID string) (*QueueSummary, error) {
	if jobID == "" {
		return nil, errors.New("job id is required")
	}

	var summary QueueSummary
	if err := r.GetDB(ctx).Model(&JobQueue{}).Where("job_id = ?", jobID).Count(&summary.Total).Error; err != nil {
		return nil, err
	}
	if err := r.GetDB(ctx).Model(&JobQueue{}).Where("job_id = ? AND status = ?", jobID, JobQueueStatusCreated).Count(&summary.Created).Error; err != nil {
		return nil, err
	}
	if err := r.GetDB(ctx).Model(&JobQueue{}).Where("job_id = ? AND status = ?", jobID, JobQueueStatusPublished).Count(&summary.Published).Error; err != nil {
		return nil, err
	}
	if err := r.GetDB(ctx).Model(&JobQueue{}).Where("job_id = ? AND status = ?", jobID, JobQueueStatusFailed).Count(&summary.Failed).Error; err != nil {
		return nil, err
	}

	return &summary, nil
}

func (r *repository) GetQueueSummaryByFilter(ctx context.Context, filter QueueSummaryFilter) (*QueueSummary, error) {
	db := r.GetDB(ctx).Model(&JobQueue{})

	if filter.JobID != "" {
		db = db.Where("job_id = ?", filter.JobID)
	}
	if filter.From != nil {
		db = db.Where("created_at >= ?", *filter.From)
	}
	if filter.To != nil {
		db = db.Where("created_at <= ?", *filter.To)
	}

	var summary QueueSummary
	if err := db.Count(&summary.Total).Error; err != nil {
		return nil, err
	}
	if err := db.Where("status = ?", JobQueueStatusCreated).Count(&summary.Created).Error; err != nil {
		return nil, err
	}
	if err := db.Where("status = ?", JobQueueStatusPublished).Count(&summary.Published).Error; err != nil {
		return nil, err
	}
	if err := db.Where("status = ?", JobQueueStatusFailed).Count(&summary.Failed).Error; err != nil {
		return nil, err
	}

	return &summary, nil
}
