package job

import (
	"database/sql/driver"
	"encoding/json"
	"strings"
	"time"
	"worker-controller/internal/common"
)

type Job struct {
	common.BaseModel
	Type     JobType     `json:"type" gorm:"type:text;not null"`
	Runner   string      `json:"runner" gorm:"type:text;not null"`
	Priority JobPriority `json:"priority" gorm:"type:text;default:'normal'"`
	Topic    string      `json:"topic,omitempty" gorm:"type:text"`

	Status JobStatus     `json:"status" gorm:"type:text;default:'created'"`
	Source *SourceConfig `json:"source,omitempty" gorm:"type:jsonb,null"`
	Action ActionConfig  `json:"action" gorm:"type:jsonb;not null"`
}

func (Job) TableName() string {
	return "jobs"
}

func (Job) resolveTopic(priority JobPriority, customTopic string) string {
	if customTopic != "" {
		return customTopic
	}

	switch priority {
	case JobPriorityHigh:
		return JobTopicPriorityHigh
	case JobPriorityLow:
		return JobTopicPriorityLow
	default:
		return JobTopicPriorityNormal
	}
}

type JobStatus string

const (
	JobStatusCreated       JobStatus = "created"
	JobStatusExtracting    JobStatus = "extracting"
	JobStatusExtractFailed JobStatus = "extract_failed"
	JobStatusPublishing    JobStatus = "publishing"
	JobStatusPublished     JobStatus = "published"
	JobStatusFailed        JobStatus = "failed"
	JobStatusProcessing    JobStatus = "processing"
	JobStatusDone          JobStatus = "done"
)

type JobPriority string

const (
	JobPriorityHigh   JobPriority = "high"
	JobPriorityNormal JobPriority = "normal"
	JobPriorityLow    JobPriority = "low"
)

const (
	JobTopicPriorityHigh   string = "jobs.high"
	JobTopicPriorityNormal string = "jobs.normal"
	JobTopicPriorityLow    string = "jobs.low"
)

type JobType string

const (
	JobTypeSingle     JobType = "single"
	JobTypeDatasource JobType = "datasource"
)

type JobQueue struct {
	common.BaseModel
	JobID    string          `json:"job_id" gorm:"type:uuid;not null;index"`
	Data     json.RawMessage `json:"data" gorm:"type:jsonb;not null"`
	Action   ActionConfig    `json:"action" gorm:"type:jsonb;not null"`
	Attempts int             `json:"attempts" gorm:"type:integer;default:0;not null"`
	Result   json.RawMessage `json:"result,omitempty" gorm:"type:jsonb"`
	Status   JobQueueStatus  `json:"status" gorm:"type:text;default:'created'"`
}

func (JobQueue) TableName() string {
	return "job_queues"
}

type JobQueueStatus string

const (
	JobQueueStatusCreated   JobQueueStatus = "created"
	JobQueueStatusPublished JobQueueStatus = "published"
	JobQueueStatusFailed    JobQueueStatus = "failed"
	JobQueueStatusDone      JobQueueStatus = "done"
)

type CreateJobRequest struct {
	Type     JobType          `json:"type" validate:"required,oneof=single datasource"`
	Runner   string           `json:"runner" validate:"required"`
	Priority JobPriority      `json:"priority" validate:"omitempty,oneof=high normal low"`
	Topic    *string          `json:"topic,omitempty"`
	Action   ActionConfig     `json:"action" validate:"required"`
	Source   *SourceConfig    `json:"source" validate:"omitempty,required_if=Type datasource"`
	Data     *json.RawMessage `json:"data,omitempty" validate:"omitempty,required_if=Type single"`
}

func (r *CreateJobRequest) NormalizedPriority() JobPriority {
	if r.Priority == "" {
		return JobPriorityNormal
	}
	return r.Priority
}

func (r *CreateJobRequest) TopicValue() string {
	if r.Topic == nil {
		return ""
	}
	return *r.Topic
}

type ActionConfig struct {
	URL       string            `json:"url" validate:"required,url"`
	Method    string            `json:"method,omitempty" validate:"omitempty,oneof=GET POST PUT PATCH DELETE"`
	Headers   map[string]string `json:"headers,omitempty"`
	TimeoutMS int               `json:"timeout_ms,omitempty" validate:"omitempty,min=1,max=120000"`
}

func (a ActionConfig) Value() (driver.Value, error) {
	return common.JSONValue(a)
}

func (a *ActionConfig) Scan(value interface{}) error {
	return common.ScanJSON(value, a, "ActionConfig")
}

type SourceConfig struct {
	URL       string                 `json:"url" validate:"required,url"`
	Method    string                 `json:"method,omitempty" validate:"omitempty,oneof=GET POST PUT PATCH DELETE"`
	Headers   map[string]string      `json:"headers,omitempty"`
	TimeoutMS int                    `json:"timeout_ms,omitempty" validate:"omitempty,min=1,max=120000"`
	Body      map[string]interface{} `json:"body,omitempty"`
}

func (s SourceConfig) Value() (driver.Value, error) {
	return common.JSONValue(s)
}

func (s *SourceConfig) Scan(value interface{}) error {
	return common.ScanJSON(value, s, "SourceConfig")
}

func (s *SourceConfig) NormalizedMethod() string {
	if s.Method == "" {
		return "GET"
	}
	return strings.ToUpper(s.Method)
}

func (a *ActionConfig) NormalizedMethod() string {
	if a.Method == "" {
		return "POST"
	}
	return strings.ToUpper(a.Method)
}

type QueueExecutionPayload struct {
	Action ActionConfig    `json:"action"`
	Data   json.RawMessage `json:"data"`
}

type PublishedQueueMessage struct {
	JobID   string          `json:"job_id"`
	QueueId string          `json:"queue_id"`
	Action  ActionConfig    `json:"action"`
	Data    json.RawMessage `json:"data"`
}

type QueueStatusUpdateMessage struct {
	JobID   string                 `json:"job_id"`
	QueueID string                 `json:"queue_id"`
	Status  string                 `json:"status"`
	Result  map[string]interface{} `json:"result,omitempty"`
}

type QueueMessageMeta struct {
	ID      string  `json:"id"`
	Topic   string  `json:"topic"`
	Status  string  `json:"status"`
	Attempt int     `json:"attempt"`
	Type    JobType `json:"type"`
}

type CreateJobResponse struct {
	JobID         string `json:"job_id"`
	Status        string `json:"status"`
	ResolvedTopic string `json:"resolved_topic,omitempty"`
}

type JobFilter struct {
	Status string
	Runner string
	Page   int
	Limit  int
}

type QueueFilter struct {
	Status string
	JobID  string
	Page   int
	Limit  int
}

type QueueSummary struct {
	Total     int64 `json:"total"`
	Created   int64 `json:"created"`
	Published int64 `json:"published"`
	Failed    int64 `json:"failed"`
}

type QueueSummaryFilter struct {
	JobID string
	From  *time.Time
	To    *time.Time
}

type RetryQueueRequest struct {
	JobID string `json:"job_id,omitempty"`
}

type RetryQueueResponse struct {
	Retried int `json:"retried"`
	Skipped int `json:"skipped"`
}

type ReportExecutionResultRequest struct {
	JobID  string          `json:"job_id" validate:"required"`
	Runner string          `json:"runner" validate:"required"`
	Status string          `json:"status" validate:"required,oneof=success failed"`
	Error  string          `json:"error,omitempty"`
	Meta   json.RawMessage `json:"meta,omitempty"`
}

type DataSourceResult struct {
	Success    bool              `json:"success"`
	Error      string            `json:"error,omitempty"`
	Data       []json.RawMessage `json:"data,omitempty"`
	NextCursor string            `json:"next_cursor,omitempty"`
}
