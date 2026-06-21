package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"taskforge/internal/domain"
)

const taskCacheTTL = 5 * time.Minute

type TaskCache struct {
	client *redis.Client
}

func NewTaskCache(client *redis.Client) TaskCache {
	return TaskCache{client: client}
}

func (c TaskCache) GetTeamTasks(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, bool, error) {
	raw, err := c.client.Get(ctx, cacheKey(filter)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, false, nil
		}
		return nil, false, err
	}
	var tasks []domain.Task
	if err := json.Unmarshal(raw, &tasks); err != nil {
		return nil, false, err
	}
	return tasks, true, nil
}

func (c TaskCache) SetTeamTasks(ctx context.Context, filter domain.TaskFilter, tasks []domain.Task) error {
	raw, err := json.Marshal(tasks)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, cacheKey(filter), raw, taskCacheTTL).Err()
}

func (c TaskCache) DeleteTeam(ctx context.Context, teamID int64) error {
	pattern := fmt.Sprintf("tasks:team:%d:*", teamID)
	iter := c.client.Scan(ctx, 0, pattern, 100).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}
	return c.client.Del(ctx, keys...).Err()
}

func cacheKey(filter domain.TaskFilter) string {
	parts := []string{
		"tasks",
		"team",
		strconv.FormatInt(filter.TeamID, 10),
		"page",
		strconv.Itoa(filter.Page),
		"size",
		strconv.Itoa(filter.PageSize),
	}
	if filter.Status != nil {
		parts = append(parts, "status", string(*filter.Status))
	}
	if filter.AssigneeID != nil {
		parts = append(parts, "assignee", strconv.FormatInt(*filter.AssigneeID, 10))
	}
	return strings.Join(parts, ":")
}
