package ports

import (
	"context"
	"time"

	"taskforge/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User) (domain.User, error)
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	FindByID(ctx context.Context, id int64) (domain.User, error)
}

type TeamRepository interface {
	CreateWithOwner(ctx context.Context, team domain.Team, ownerID int64) (domain.Team, error)
	ListByUser(ctx context.Context, userID int64) ([]domain.Team, error)
	AddMember(ctx context.Context, teamID int64, userID int64, role domain.TeamRole) error
	GetMemberRole(ctx context.Context, teamID int64, userID int64) (domain.TeamRole, error)
	IsMember(ctx context.Context, teamID int64, userID int64) (bool, error)
}

type TaskRepository interface {
	Create(ctx context.Context, task domain.Task) (domain.Task, error)
	GetByID(ctx context.Context, id int64) (domain.Task, error)
	List(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, error)
	UpdateWithHistory(ctx context.Context, task domain.Task, changes []domain.TaskChange, changedBy int64) (domain.Task, error)
	History(ctx context.Context, taskID int64) ([]domain.TaskHistory, error)
}

type ReportRepository interface {
	TeamSummaryDoneLast7(ctx context.Context) ([]domain.TeamSummary, error)
	TopCreatorsByTeam(ctx context.Context, month time.Time) ([]domain.TopCreator, error)
	InvalidAssignees(ctx context.Context) ([]domain.InvalidAssigneeTask, error)
}
