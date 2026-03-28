package job

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"worker-controller/internal/common"
	"worker-controller/internal/config"
	"worker-controller/pkg/kafka"

	"gorm.io/gorm"
)

type Service interface {
	CreateJob(ctx context.Context, req *CreateJobRequest) (*CreateJobResponse, error)
	GetJob(ctx context.Context, id string) (*Job, *QueueSummary, error)
	GetAllJobs(ctx context.Context, filter JobFilter) ([]Job, int64, error)
	GetQueue(ctx context.Context, id string) (*JobQueue, error)
	GetAllQueues(ctx context.Context, filter QueueFilter) ([]JobQueue, int64, error)
	GetQueueSummaryByFilter(ctx context.Context, filter QueueSummaryFilter) (*QueueSummary, error)
	RetryJob(ctx context.Context, id string) (*CreateJobResponse, error)
	RetryQueueByID(ctx context.Context, id string) (string, error)
	RetryQueue(ctx context.Context, req *RetryQueueRequest) (*RetryQueueResponse, error)
	HandleQueueStatusUpdate(ctx context.Context, payload *QueueStatusUpdateMessage) error
}

type service struct {
	repo      Repository
	txManager common.TxManager
	publisher kafka.Publisher
	topics    config.KafkaConfig
	http      *http.Client
}

func NewService(repo Repository, txManager common.TxManager, publisher kafka.Publisher, cfg *config.Config) Service {
	return &service{
		repo:      repo,
		txManager: txManager,
		publisher: publisher,
		topics:    cfg.Kafka,
		http:      &http.Client{},
	}
}

func (s *service) CreateJob(ctx context.Context, req *CreateJobRequest) (*CreateJobResponse, error) {
	if req.Type == JobTypeSingle {
		return s.createSingleJob(ctx, req)
	}
	return s.createDatasourceJob(ctx, req, nil)
}

func (s *service) GetJob(ctx context.Context, id string) (*Job, *QueueSummary, error) {
	job, err := s.repo.GetJobByID(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	summary, err := s.repo.GetQueueSummary(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	return job, summary, nil
}

func (s *service) GetAllJobs(ctx context.Context, filter JobFilter) ([]Job, int64, error) {
	return s.repo.ListJobs(ctx, filter)
}

func (s *service) GetQueue(ctx context.Context, id string) (*JobQueue, error) {
	return s.repo.GetQueueByID(ctx, id)
}

func (s *service) GetAllQueues(ctx context.Context, filter QueueFilter) ([]JobQueue, int64, error) {
	return s.repo.ListQueues(ctx, filter)
}

func (s *service) GetQueueSummaryByFilter(ctx context.Context, filter QueueSummaryFilter) (*QueueSummary, error) {
	return s.repo.GetQueueSummaryByFilter(ctx, filter)
}

func (s *service) RetryJob(ctx context.Context, id string) (*CreateJobResponse, error) {
	job, err := s.repo.GetJobByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if job.Type != JobTypeDatasource {
		return nil, errors.New("only datasource job can be retried")
	}

	if job.Status != JobStatusExtractFailed {
		return nil, errors.New("job is not in failed status")
	}

	_, total, err := s.repo.ListQueues(ctx, QueueFilter{JobID: job.ID})
	if err != nil {
		return nil, errors.New("failed to get queue list")
	}

	if total > 0 {
		return nil, errors.New("cannot retry job with existing queues")
	}

	return s.createDatasourceJob(ctx, nil, &job.ID)
}

func (s *service) RetryQueueByID(ctx context.Context, id string) (string, error) {
	queue, err := s.repo.GetQueueByID(ctx, id)
	if err != nil {
		return "", err
	}
	if queue.Status != JobQueueStatusFailed {
		return "", errors.New("queue is not in failed status")
	}

	if err := s.publishQueue(ctx, queue); err != nil {
		return "", err
	}

	if err := s.repo.UpdateQueuePublishStatus(ctx, queue.ID, &JobQueue{
		Status:   JobQueueStatusPublished,
		Attempts: queue.Attempts + 1,
	}); err != nil {
		return "", err
	}

	return queue.ID, nil
}

func (s *service) RetryQueue(ctx context.Context, req *RetryQueueRequest) (*RetryQueueResponse, error) {
	if req == nil {
		return nil, errors.New("request is required")
	}

	queues, err := s.repo.ListFailedQueues(ctx, req.JobID)
	if err != nil {
		return nil, err
	}

	ret := &RetryQueueResponse{}
	for i := range queues {
		if err := s.publishQueue(ctx, &queues[i]); err != nil {
			ret.Skipped++
			continue
		}
		ret.Retried++
	}

	return ret, nil
}

func (s *service) HandleQueueStatusUpdate(ctx context.Context, payload *QueueStatusUpdateMessage) error {
	if payload == nil {
		return errors.New("payload is required")
	}
	if strings.TrimSpace(payload.QueueID) == "" {
		return errors.New("queue_id is required")
	}

	queue, err := s.repo.GetQueueByID(ctx, payload.QueueID)
	if err != nil {
		return err
	}
	job, err := s.repo.GetJobByID(ctx, queue.JobID)
	if err != nil {
		return err
	}

	var mappedStatus JobQueueStatus
	switch strings.ToLower(strings.TrimSpace(payload.Status)) {
	case "success":
		mappedStatus = JobQueueStatusDone
	case "failed":
		mappedStatus = JobQueueStatusFailed
	default:
		return fmt.Errorf("unsupported queue status: %s", payload.Status)
	}

	resultBytes := []byte("{}")
	if payload.Result != nil {
		b, err := json.Marshal(payload.Result)
		if err != nil {
			return err
		}
		resultBytes = b
	}

	if err := s.repo.UpdateQueuePublishStatus(ctx, queue.ID, &JobQueue{
		Status:   mappedStatus,
		Attempts: queue.Attempts,
		Result:   resultBytes,
	}); err != nil {
		return err
	}

	// if queue all done or failed, update job status to done or failed
	// for single job, if any queue failed, job is failed . job status still processing
	// for datasource job, if all queue failed, job is failed. if all queue done or failed, job is done. job status still processing

	if (mappedStatus == JobQueueStatusDone || mappedStatus == JobQueueStatusFailed) && job.Type == JobTypeDatasource {
		summary, err := s.repo.GetQueueSummary(ctx, queue.JobID)
		if err != nil {
			return err
		}

		jobStatus := JobStatusProcessing
		switch summary.Total {
		case summary.Failed:
			jobStatus = JobStatusFailed
		case summary.Published + summary.Failed:
			jobStatus = JobStatusDone
		}

		if err := s.repo.UpdateJobStatus(ctx, queue.JobID, jobStatus); err != nil {
			return err
		}
	}

	return nil
}

func (s *service) createSingleJob(ctx context.Context, req *CreateJobRequest) (*CreateJobResponse, error) {
	var (
		job           *Job
		queue         *JobQueue
		resolvedTopic string
	)

	err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		existing, err := s.repo.FindSingleJobForToday(txCtx, req)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		resolvedPriority := req.NormalizedPriority()
		resolvedTopic := req.TopicValue()

		if existing != nil {
			job = existing
		} else {
			job = &Job{
				Type:     JobTypeSingle,
				Runner:   req.Runner,
				Priority: resolvedPriority,
				Topic:    s.resolveTopic(resolvedPriority, resolvedTopic),
				Source:   req.Source,
				Action:   req.Action,
				Status:   JobStatusCreated,
			}
			if err := s.repo.CreateJob(txCtx, job); err != nil {
				return err
			}
		}

		queue, err = s.createQueueForJob(txCtx, job, req.Data)
		if err != nil {
			return err
		}

		resolvedTopic = job.Topic
		return nil
	})
	if err != nil {
		return nil, err
	}

	if err := s.publishQueue(ctx, queue); err != nil {
		return nil, err
	}

	return &CreateJobResponse{JobID: job.ID, Status: string(job.Status), ResolvedTopic: resolvedTopic}, nil
}

func (s *service) createDatasourceJob(ctx context.Context, req *CreateJobRequest, jobId *string) (*CreateJobResponse, error) {
	var job *Job

	// Get existing job if jobId is provided (for retry), otherwise create a new job
	if jobId != nil {
		jobDetail, err := s.repo.GetJobByID(ctx, *jobId)
		if err != nil {
			return nil, errors.New("job not found for retry")
		}
		job = jobDetail
	}

	// Create a new job record if not retrying an existing job
	if job == nil {
		err := s.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
			resolvedPriority := req.NormalizedPriority()
			resolvedTopic := req.TopicValue()
			job = &Job{
				Type:     JobTypeDatasource,
				Status:   JobStatusCreated,
				Runner:   req.Runner,
				Source:   req.Source,
				Action:   req.Action,
				Priority: resolvedPriority,
				Topic:    s.resolveTopic(resolvedPriority, resolvedTopic),
			}
			return s.repo.CreateJob(txCtx, job)
		})
		if err != nil {
			return nil, err
		}
	}

	go s.runDatasourceExtraction(context.Background(), job)

	return &CreateJobResponse{JobID: job.ID, Status: string(job.Status), ResolvedTopic: job.Topic}, nil
}

func (s *service) runDatasourceExtraction(ctx context.Context, job *Job) {
	if err := s.repo.UpdateJobStatus(ctx, job.ID, JobStatusExtracting); err != nil {
		return
	}

	records, err := s.fetchDatasourceRecords(ctx, job.Source)
	if err != nil {
		_ = s.repo.UpdateJobStatus(ctx, job.ID, JobStatusExtractFailed)
		return
	}

	_ = s.repo.UpdateJobStatus(ctx, job.ID, JobStatusPublishing)

	for i := range records {
		queue, qErr := s.createQueueForJob(ctx, job, &records[i])
		if qErr != nil {
			continue
		}
		_ = s.publishQueue(ctx, queue)
	}

	_ = s.repo.UpdateJobStatus(ctx, job.ID, JobStatusPublished)
}

func (s *service) createQueueForJob(ctx context.Context, job *Job, record *json.RawMessage) (*JobQueue, error) {
	if job == nil {
		return nil, errors.New("job is required")
	}
	execPayload := QueueExecutionPayload{
		Action: ActionConfig{
			URL:       job.Action.URL,
			Method:    job.Action.Method,
			Headers:   job.Action.Headers,
			TimeoutMS: job.Action.TimeoutMS,
		},
		Data: *record,
	}
	raw, err := json.Marshal(execPayload)
	if err != nil {
		return nil, err
	}

	queue := &JobQueue{
		JobID:    job.ID,
		Data:     raw,
		Action:   job.Action,
		Attempts: 0,
		Status:   JobQueueStatusCreated,
	}
	if err := s.repo.CreateQueue(ctx, queue); err != nil {
		return nil, err
	}
	return queue, nil
}

func (s *service) publishQueue(ctx context.Context, queue *JobQueue) error {
	if queue == nil {
		return errors.New("queue is required")
	}

	var execPayload QueueExecutionPayload
	if err := json.Unmarshal(queue.Data, &execPayload); err != nil {
		return err
	}

	job, err := s.repo.GetJobByID(ctx, queue.JobID)
	if err != nil {
		return err
	}

	payload := PublishedQueueMessage{
		JobID:   queue.JobID,
		QueueId: queue.ID,
		Action:  queue.Action,
		Data:    queue.Data,
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	err = s.publisher.Publish(ctx, job.Topic, queue.ID, b)
	if err != nil {
		_ = s.repo.UpdateQueuePublishStatus(ctx, queue.ID, &JobQueue{
			Status:   JobQueueStatusFailed,
			Attempts: 0,
			Result:   []byte(fmt.Sprintf(`{"error":%q}`, err.Error())),
		})
		_ = s.repo.UpdateJobStatus(ctx, queue.JobID, JobStatusFailed)
		return err
	}

	if uErr := s.repo.UpdateQueuePublishStatus(ctx, queue.ID, &JobQueue{
		Status:   JobQueueStatusPublished,
		Attempts: 0,
	}); uErr != nil {
		return uErr
	}

	jobStatus := JobStatusProcessing
	if job.Type == JobTypeDatasource {
		jobStatus = JobStatusProcessing
	}
	return s.repo.UpdateJobStatus(ctx, queue.JobID, jobStatus)
}

func (s *service) resolveTopic(priority JobPriority, override string) string {
	if override != "" {
		return override
	}
	switch priority {
	case JobPriorityHigh:
		return s.topics.TopicHigh
	case JobPriorityLow:
		return s.topics.TopicLow
	default:
		return s.topics.TopicNormal
	}
}

func (s *service) fetchDatasourceRecords(ctx context.Context, cfg *SourceConfig) ([]json.RawMessage, error) {
	if cfg.URL == "" {
		return nil, errors.New("endpoint is required")
	}

	all := make([]json.RawMessage, 0)
	var nextCursor string

	processing := true

	for processing {
		reqBody := cloneMap(cfg.Body)

		if nextCursor != "" {
			reqBody["cursor"] = nextCursor
		}

		b, err := json.Marshal(reqBody)
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, cfg.NormalizedMethod(), cfg.URL, bytes.NewReader(b))
		if err != nil {
			return nil, err
		}
		for k, v := range cfg.Headers {
			req.Header.Set(k, v)
		}

		resp, err := s.http.Do(req)
		if err != nil {
			return nil, err
		}
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("datasource non-2xx status: %d", resp.StatusCode)
		}

		var parsed DataSourceResult
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, fmt.Errorf("invalid datasource response format: %w", err)
		}

		all = append(all, parsed.Data...)
		if parsed.NextCursor != "" {
			nextCursor = parsed.NextCursor
		} else {
			processing = false
		}
	}

	return all, nil
}

func reqActionFromPayload(payload json.RawMessage) ActionConfig {
	var execPayload QueueExecutionPayload
	if err := json.Unmarshal(payload, &execPayload); err == nil && strings.TrimSpace(execPayload.Action.URL) != "" {
		return execPayload.Action
	}
	return ActionConfig{}
}

func resolveNextURL(baseURL string, next string) string {
	u, err := url.Parse(next)
	if err == nil && u.IsAbs() {
		return next
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return ""
	}
	ref, err := url.Parse(next)
	if err != nil {
		return ""
	}
	return base.ResolveReference(ref).String()

}

func cloneMap(in map[string]interface{}) map[string]interface{} {
	if in == nil {
		return make(map[string]interface{})
	}
	out := make(map[string]interface{}, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
