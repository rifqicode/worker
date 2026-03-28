package executor

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type ActionConfig struct {
	URL       string            `json:"url" validate:"required,url"`
	Method    string            `json:"method,omitempty" validate:"omitempty,oneof=GET POST PUT PATCH DELETE"`
	Headers   map[string]string `json:"headers,omitempty"`
	TimeoutMS int               `json:"timeout_ms,omitempty" validate:"omitempty,min=1,max=120000"`
}

type PublishedQueueMessage struct {
	JobID   string          `json:"job_id"`
	QueueId string          `json:"queue_id"`
	Action  ActionConfig    `json:"action"`
	Data    json.RawMessage `json:"data"`
}

type Result struct {
	Error      string      `json:"error"`
	Detail     string      `json:"detail,omitempty"`
	StatusCode int         `json:"status_code,omitempty"`
	Response   interface{} `json:"response,omitempty"`
}

type Response struct {
	JobID   string          `json:"job_id"`
	QueueId string          `json:"queue_id"`
	Action  ActionConfig    `json:"action"`
	Data    json.RawMessage `json:"data"`
	Status  string          `json:"status"`
	Result  *Result         `json:"result,omitempty"`
}

func parseJSONOrWrapRaw(body []byte) map[string]interface{} {
	var obj map[string]interface{}
	if err := json.Unmarshal(body, &obj); err == nil {
		return obj
	}

	var anyValue interface{}
	if err := json.Unmarshal(body, &anyValue); err == nil {
		return map[string]interface{}{"value": anyValue}
	}

	return map[string]interface{}{"raw": string(body)}
}

func ExecuteJob(msg *kafka.Message) Response {
	var queueMsg PublishedQueueMessage
	if err := json.Unmarshal(msg.Value, &queueMsg); err != nil {
		return Response{
			Status: "fatal error",
			Result: &Result{
				Error:  "failed to unmarshal queue message",
				Detail: err.Error(),
			},
		}
	}

	reqBody := queueMsg.Data
	action := queueMsg.Action

	response := Response{
		JobID:   queueMsg.JobID,
		QueueId: queueMsg.QueueId,
		Action:  action,
		Data:    reqBody,
		Status:  "pending",
	}

	b, err := json.Marshal(reqBody)
	if err != nil {
		response.Status = "failed"
		response.Result = &Result{
			Error:  "failed to marshal request body",
			Detail: err.Error(),
		}
		return response
	}

	client := &http.Client{
		Timeout: time.Duration(queueMsg.Action.TimeoutMS), // timeout in milliseconds
		Transport: &http.Transport{
			MaxIdleConns:        100,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 5 * time.Second,
		},
	}

	req, err := http.NewRequestWithContext(context.Background(), action.Method, action.URL, bytes.NewBuffer(b))
	if err != nil {
		response.Status = "failed"
		response.Result = &Result{
			Error:  "failed to create request",
			Detail: err.Error(),
		}
		return response
	}
	req.Header.Set("Accept", "application/json")

	for key, value := range action.Headers {
		req.Header.Set(key, value)
	}

	resp, err := client.Do(req)
	if err != nil {
		response.Status = "failed"
		response.Result = &Result{
			Error:  "failed to execute request",
			Detail: err.Error(),
		}
		return response
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		response.Status = "failed"
		response.Result = &Result{
			Error:  "failed to read response body",
			Detail: err.Error(),
		}
		return response
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		response.Status = "failed"
		response.Result = &Result{
			Error:      "received non-2xx response",
			StatusCode: resp.StatusCode,
			Response:   parseJSONOrWrapRaw(body),
		}
		return response
	}

	response.Status = "success"
	response.Result = &Result{
		StatusCode: resp.StatusCode,
		Response:   parseJSONOrWrapRaw(body),
	}
	return response
}
