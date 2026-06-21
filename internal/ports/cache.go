package ports

import (
	"context"

	"taskforge/internal/domain"
)

type TaskCache interface {
	GetTeamTasks(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, bool, error)
	SetTeamTasks(ctx context.Context, filter domain.TaskFilter, tasks []domain.Task) error
	DeleteTeam(ctx context.Context, teamID int64) error
}
