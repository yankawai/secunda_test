package usecase

import (
	"context"
	"fmt"
	"strings"

	"taskforge/internal/domain"
	"taskforge/internal/ports"
)

const (
	defaultPage     = 1
	defaultPageSize = 20
	maxPageSize     = 100
)

type TaskService struct {
	tasks ports.TaskRepository
	teams ports.TeamRepository
	cache ports.TaskCache
}

type CreateTaskInput struct {
	TeamID      int64
	Title       string
	Description string
	Status      domain.TaskStatus
	AssigneeID  *int64
}

type UpdateTaskInput struct {
	Title       *string
	Description *string
	Status      *domain.TaskStatus
	AssigneeID  **int64
}

func NewTaskService(tasks ports.TaskRepository, teams ports.TeamRepository, cache ports.TaskCache) TaskService {
	return TaskService{tasks: tasks, teams: teams, cache: cache}
}

func (s TaskService) Create(ctx context.Context, actorID int64, input CreateTaskInput) (domain.Task, error) {
	title := strings.TrimSpace(input.Title)
	if actorID <= 0 || input.TeamID <= 0 || title == "" {
		return domain.Task{}, domain.ErrInvalidInput
	}
	status := input.Status
	if status == "" {
		status = domain.TaskTodo
	}
	if !status.Valid() {
		return domain.Task{}, domain.ErrInvalidInput
	}
	if err := s.requireMember(ctx, input.TeamID, actorID); err != nil {
		return domain.Task{}, err
	}
	if err := s.validateAssignee(ctx, input.TeamID, input.AssigneeID); err != nil {
		return domain.Task{}, err
	}
	task, err := s.tasks.Create(ctx, domain.Task{
		TeamID:      input.TeamID,
		Title:       title,
		Description: strings.TrimSpace(input.Description),
		Status:      status,
		AssigneeID:  input.AssigneeID,
		CreatedBy:   actorID,
	})
	if err != nil {
		return domain.Task{}, err
	}
	_ = s.cache.DeleteTeam(ctx, input.TeamID)
	return task, nil
}

func (s TaskService) List(ctx context.Context, actorID int64, filter domain.TaskFilter) ([]domain.Task, error) {
	if actorID <= 0 || filter.TeamID <= 0 {
		return nil, domain.ErrInvalidInput
	}
	filter = normalizeFilter(filter)
	if filter.Status != nil && !filter.Status.Valid() {
		return nil, domain.ErrInvalidInput
	}
	if err := s.requireMember(ctx, filter.TeamID, actorID); err != nil {
		return nil, err
	}
	if tasks, ok, err := s.cache.GetTeamTasks(ctx, filter); err == nil && ok {
		return tasks, nil
	}
	tasks, err := s.tasks.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	_ = s.cache.SetTeamTasks(ctx, filter, tasks)
	return tasks, nil
}

func (s TaskService) Update(ctx context.Context, actorID int64, taskID int64, input UpdateTaskInput) (domain.Task, error) {
	if actorID <= 0 || taskID <= 0 {
		return domain.Task{}, domain.ErrInvalidInput
	}
	existing, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return domain.Task{}, err
	}
	if err := s.requireMember(ctx, existing.TeamID, actorID); err != nil {
		return domain.Task{}, err
	}

	next := existing
	var changes []domain.TaskChange
	if input.Title != nil {
		value := strings.TrimSpace(*input.Title)
		if value == "" {
			return domain.Task{}, domain.ErrInvalidInput
		}
		if value != existing.Title {
			changes = append(changes, change("title", existing.Title, value))
			next.Title = value
		}
	}
	if input.Description != nil {
		value := strings.TrimSpace(*input.Description)
		if value != existing.Description {
			changes = append(changes, change("description", existing.Description, value))
			next.Description = value
		}
	}
	if input.Status != nil {
		if !input.Status.Valid() {
			return domain.Task{}, domain.ErrInvalidInput
		}
		if *input.Status != existing.Status {
			changes = append(changes, change("status", string(existing.Status), string(*input.Status)))
			next.Status = *input.Status
		}
	}
	if input.AssigneeID != nil {
		if err := s.validateAssignee(ctx, existing.TeamID, *input.AssigneeID); err != nil {
			return domain.Task{}, err
		}
		if !sameInt64Ptr(existing.AssigneeID, *input.AssigneeID) {
			changes = append(changes, ptrChange("assignee_id", existing.AssigneeID, *input.AssigneeID))
			next.AssigneeID = *input.AssigneeID
		}
	}
	if len(changes) == 0 {
		return existing, nil
	}
	updated, err := s.tasks.UpdateWithHistory(ctx, next, changes, actorID)
	if err != nil {
		return domain.Task{}, err
	}
	_ = s.cache.DeleteTeam(ctx, existing.TeamID)
	return updated, nil
}

func (s TaskService) History(ctx context.Context, actorID int64, taskID int64) ([]domain.TaskHistory, error) {
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := s.requireMember(ctx, task.TeamID, actorID); err != nil {
		return nil, err
	}
	return s.tasks.History(ctx, taskID)
}

func (s TaskService) requireMember(ctx context.Context, teamID int64, userID int64) error {
	ok, err := s.teams.IsMember(ctx, teamID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrForbidden
	}
	return nil
}

func (s TaskService) validateAssignee(ctx context.Context, teamID int64, assigneeID *int64) error {
	if assigneeID == nil {
		return nil
	}
	ok, err := s.teams.IsMember(ctx, teamID, *assigneeID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrInvalidInput
	}
	return nil
}

func normalizeFilter(filter domain.TaskFilter) domain.TaskFilter {
	if filter.Page <= 0 {
		filter.Page = defaultPage
	}
	if filter.PageSize <= 0 {
		filter.PageSize = defaultPageSize
	}
	if filter.PageSize > maxPageSize {
		filter.PageSize = maxPageSize
	}
	return filter
}

func change(field string, oldValue string, newValue string) domain.TaskChange {
	return domain.TaskChange{FieldName: field, OldValue: &oldValue, NewValue: &newValue}
}

func ptrChange(field string, oldValue *int64, newValue *int64) domain.TaskChange {
	return domain.TaskChange{
		FieldName: field,
		OldValue:  int64String(oldValue),
		NewValue:  int64String(newValue),
	}
}

func int64String(value *int64) *string {
	if value == nil {
		return nil
	}
	encoded := fmt.Sprintf("%d", *value)
	return &encoded
}

func sameInt64Ptr(left *int64, right *int64) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}
