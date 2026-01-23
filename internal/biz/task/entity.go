// Package task 任务领域 - Entity
package task

import "time"

// Task 探测任务领域实体
type Task struct {
	ID           int64
	Name         string
	Url          string
	Method       string
	Headers      map[string]string
	Body         string
	KeywordCheck string
	CronSpec     string
	TimeoutSec   int
	Status       int // 1: Enabled, 0: Disabled
	CreatedAt    time.Time
}
