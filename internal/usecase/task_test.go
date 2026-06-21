package usecase

import (
	"context"
	"errors"
	"testing"

	"taskforge/internal/domain"
)

func TestTaskServiceCreateRejectsNonMember(t *testing.T) {
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{}}
	service := NewTaskService(&fakeTaskRepository{}, teamRepo, &fakeTaskCache{})

	_, err := service.Create(context.Background(), 10, CreateTaskInput{
		TeamID: 1,
		Title:  "Prepare release",
	})

	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestTaskServiceCreateValidatesInput(t *testing.T) {
	service := NewTaskService(&fakeTaskRepository{}, &fakeTeamRepository{}, &fakeTaskCache{})

	_, err := service.Create(context.Background(), 10, CreateTaskInput{TeamID: 1, Title: " "})

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTaskServiceCreateRejectsInvalidStatus(t *testing.T) {
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember},
	}}
	service := NewTaskService(&fakeTaskRepository{}, teamRepo, &fakeTaskCache{})

	_, err := service.Create(context.Background(), 10, CreateTaskInput{
		TeamID: 1,
		Title:  "Task",
		Status: domain.TaskStatus("blocked"),
	})

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTaskServiceCreateRejectsAssigneeOutsideTeam(t *testing.T) {
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember},
	}}
	service := NewTaskService(&fakeTaskRepository{}, teamRepo, &fakeTaskCache{})
	assigneeID := int64(20)

	_, err := service.Create(context.Background(), 10, CreateTaskInput{
		TeamID:     1,
		Title:      "Prepare release",
		AssigneeID: &assigneeID,
	})

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTaskServiceCreatePersistsTaskAndInvalidatesCache(t *testing.T) {
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember, 20: domain.RoleMember},
	}}
	cache := &fakeTaskCache{}
	taskRepo := &fakeTaskRepository{}
	service := NewTaskService(taskRepo, teamRepo, cache)
	assigneeID := int64(20)

	task, err := service.Create(context.Background(), 10, CreateTaskInput{
		TeamID:      1,
		Title:       " Prepare release ",
		Description: "ship it",
		AssigneeID:  &assigneeID,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	if task.ID == 0 || task.Title != "Prepare release" || task.Status != domain.TaskTodo {
		t.Fatalf("unexpected task: %+v", task)
	}
	if !cache.deletedTeam {
		t.Fatal("expected cache invalidation")
	}
}

func TestTaskServiceUpdateWritesOnlyRealChangesToHistory(t *testing.T) {
	taskRepo := &fakeTaskRepository{
		task: domain.Task{
			ID:          7,
			TeamID:      1,
			Title:       "Old",
			Description: "Old description",
			Status:      domain.TaskTodo,
			CreatedBy:   10,
		},
	}
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember},
	}}
	cache := &fakeTaskCache{}
	service := NewTaskService(taskRepo, teamRepo, cache)
	title := "New"
	status := domain.TaskDone

	updated, err := service.Update(context.Background(), 10, 7, UpdateTaskInput{
		Title:  &title,
		Status: &status,
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	if updated.Title != title || updated.Status != status {
		t.Fatalf("unexpected task: %+v", updated)
	}
	if len(taskRepo.changes) != 2 {
		t.Fatalf("expected 2 history changes, got %d", len(taskRepo.changes))
	}
	if !cache.deletedTeam {
		t.Fatal("expected cache invalidation")
	}
}

func TestTaskServiceUpdateCanClearAssignee(t *testing.T) {
	assigneeID := int64(20)
	taskRepo := &fakeTaskRepository{
		task: domain.Task{
			ID:         7,
			TeamID:     1,
			Title:      "Task",
			Status:     domain.TaskTodo,
			AssigneeID: &assigneeID,
			CreatedBy:  10,
		},
	}
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember, 20: domain.RoleMember},
	}}
	service := NewTaskService(taskRepo, teamRepo, &fakeTaskCache{})
	var cleared *int64

	updated, err := service.Update(context.Background(), 10, 7, UpdateTaskInput{
		AssigneeID: &cleared,
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	if updated.AssigneeID != nil {
		t.Fatalf("expected cleared assignee, got %+v", updated.AssigneeID)
	}
	if len(taskRepo.changes) != 1 || taskRepo.changes[0].FieldName != "assignee_id" {
		t.Fatalf("unexpected history changes: %+v", taskRepo.changes)
	}
}

func TestTaskServiceUpdateRejectsInvalidStatus(t *testing.T) {
	taskRepo := &fakeTaskRepository{
		task: domain.Task{ID: 7, TeamID: 1, Title: "Task", Status: domain.TaskTodo, CreatedBy: 10},
	}
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember},
	}}
	service := NewTaskService(taskRepo, teamRepo, &fakeTaskCache{})
	status := domain.TaskStatus("blocked")

	_, err := service.Update(context.Background(), 10, 7, UpdateTaskInput{Status: &status})

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTaskServiceUpdateRejectsEmptyTitle(t *testing.T) {
	taskRepo := &fakeTaskRepository{
		task: domain.Task{ID: 7, TeamID: 1, Title: "Task", Status: domain.TaskTodo, CreatedBy: 10},
	}
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember},
	}}
	service := NewTaskService(taskRepo, teamRepo, &fakeTaskCache{})
	title := " "

	_, err := service.Update(context.Background(), 10, 7, UpdateTaskInput{Title: &title})

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTaskServiceUpdateReturnsExistingWhenNothingChanged(t *testing.T) {
	taskRepo := &fakeTaskRepository{
		task: domain.Task{ID: 7, TeamID: 1, Title: "Task", Status: domain.TaskTodo, CreatedBy: 10},
	}
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember},
	}}
	service := NewTaskService(taskRepo, teamRepo, &fakeTaskCache{})
	title := "Task"

	updated, err := service.Update(context.Background(), 10, 7, UpdateTaskInput{Title: &title})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}

	if updated.ID != 7 || len(taskRepo.changes) != 0 {
		t.Fatalf("unexpected no-op update: task=%+v changes=%+v", updated, taskRepo.changes)
	}
}

func TestTaskServiceListUsesCacheWhenAvailable(t *testing.T) {
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember},
	}}
	cache := &fakeTaskCache{
		hit: true,
		tasks: []domain.Task{
			{ID: 1, TeamID: 1, Title: "Cached"},
		},
	}
	taskRepo := &fakeTaskRepository{}
	service := NewTaskService(taskRepo, teamRepo, cache)

	tasks, err := service.List(context.Background(), 10, domain.TaskFilter{TeamID: 1})
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}

	if len(tasks) != 1 || tasks[0].Title != "Cached" {
		t.Fatalf("unexpected cached tasks: %+v", tasks)
	}
	if taskRepo.listCalled {
		t.Fatal("repository should not be called on cache hit")
	}
}

func TestTaskServiceListUsesRepositoryOnCacheMiss(t *testing.T) {
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember},
	}}
	taskRepo := &fakeTaskRepository{task: domain.Task{ID: 3, TeamID: 1, Title: "From repo"}}
	cache := &fakeTaskCache{}
	service := NewTaskService(taskRepo, teamRepo, cache)

	tasks, err := service.List(context.Background(), 10, domain.TaskFilter{TeamID: 1, PageSize: 1000})
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}

	if len(tasks) != 1 || tasks[0].Title != "From repo" || !taskRepo.listCalled {
		t.Fatalf("unexpected repository list: tasks=%+v called=%v", tasks, taskRepo.listCalled)
	}
	if len(cache.tasks) != 1 {
		t.Fatalf("expected cache set, got %+v", cache.tasks)
	}
}

func TestTaskServiceListRejectsInvalidStatus(t *testing.T) {
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember},
	}}
	service := NewTaskService(&fakeTaskRepository{}, teamRepo, &fakeTaskCache{})
	status := domain.TaskStatus("blocked")

	_, err := service.List(context.Background(), 10, domain.TaskFilter{TeamID: 1, Status: &status})

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTaskServiceListValidatesInput(t *testing.T) {
	service := NewTaskService(&fakeTaskRepository{}, &fakeTeamRepository{}, &fakeTaskCache{})

	_, err := service.List(context.Background(), 0, domain.TaskFilter{TeamID: 1})

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTaskServiceHistoryRequiresMembership(t *testing.T) {
	taskRepo := &fakeTaskRepository{
		task:    domain.Task{ID: 7, TeamID: 1, Title: "Task"},
		history: []domain.TaskHistory{{ID: 1, TaskID: 7, FieldName: "title"}},
	}
	teamRepo := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember},
	}}
	service := NewTaskService(taskRepo, teamRepo, &fakeTaskCache{})

	history, err := service.History(context.Background(), 10, 7)
	if err != nil {
		t.Fatalf("history failed: %v", err)
	}
	if len(history) != 1 || history[0].FieldName != "title" {
		t.Fatalf("unexpected history: %+v", history)
	}
}

func TestTaskServiceHistoryRejectsNonMember(t *testing.T) {
	taskRepo := &fakeTaskRepository{
		task: domain.Task{ID: 7, TeamID: 1, Title: "Task"},
	}
	service := NewTaskService(taskRepo, &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{}}, &fakeTaskCache{})

	_, err := service.History(context.Background(), 10, 7)

	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

type fakeTaskRepository struct {
	task       domain.Task
	history    []domain.TaskHistory
	changes    []domain.TaskChange
	listCalled bool
}

func (r *fakeTaskRepository) Create(ctx context.Context, task domain.Task) (domain.Task, error) {
	task.ID = 1
	return task, nil
}

func (r *fakeTaskRepository) GetByID(ctx context.Context, id int64) (domain.Task, error) {
	if r.task.ID == id {
		return r.task, nil
	}
	return domain.Task{}, domain.ErrNotFound
}

func (r *fakeTaskRepository) List(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, error) {
	r.listCalled = true
	return []domain.Task{r.task}, nil
}

func (r *fakeTaskRepository) UpdateWithHistory(ctx context.Context, task domain.Task, changes []domain.TaskChange, changedBy int64) (domain.Task, error) {
	r.task = task
	r.changes = changes
	return task, nil
}

func (r *fakeTaskRepository) History(ctx context.Context, taskID int64) ([]domain.TaskHistory, error) {
	return r.history, nil
}

type fakeTeamRepository struct {
	members map[int64]map[int64]domain.TeamRole
}

func (r *fakeTeamRepository) CreateWithOwner(ctx context.Context, team domain.Team, ownerID int64) (domain.Team, error) {
	if r.members == nil {
		r.members = make(map[int64]map[int64]domain.TeamRole)
	}
	team.ID = int64(len(r.members) + 1)
	team.CreatedBy = ownerID
	team.Role = domain.RoleOwner
	r.members[team.ID] = map[int64]domain.TeamRole{ownerID: domain.RoleOwner}
	return team, nil
}

func (r *fakeTeamRepository) ListByUser(ctx context.Context, userID int64) ([]domain.Team, error) {
	var teams []domain.Team
	for teamID, members := range r.members {
		if role, ok := members[userID]; ok {
			teams = append(teams, domain.Team{ID: teamID, Name: "Core", CreatedBy: userID, Role: role})
		}
	}
	return teams, nil
}

func (r *fakeTeamRepository) AddMember(ctx context.Context, teamID int64, userID int64, role domain.TeamRole) error {
	if r.members == nil {
		r.members = make(map[int64]map[int64]domain.TeamRole)
	}
	if r.members[teamID] == nil {
		r.members[teamID] = make(map[int64]domain.TeamRole)
	}
	r.members[teamID][userID] = role
	return nil
}

func (r *fakeTeamRepository) GetMemberRole(ctx context.Context, teamID int64, userID int64) (domain.TeamRole, error) {
	if role, ok := r.members[teamID][userID]; ok {
		return role, nil
	}
	return "", domain.ErrNotFound
}

func (r *fakeTeamRepository) IsMember(ctx context.Context, teamID int64, userID int64) (bool, error) {
	_, ok := r.members[teamID][userID]
	return ok, nil
}

type fakeTaskCache struct {
	hit         bool
	tasks       []domain.Task
	deletedTeam bool
}

func (c *fakeTaskCache) GetTeamTasks(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, bool, error) {
	return c.tasks, c.hit, nil
}

func (c *fakeTaskCache) SetTeamTasks(ctx context.Context, filter domain.TaskFilter, tasks []domain.Task) error {
	c.tasks = tasks
	return nil
}

func (c *fakeTaskCache) DeleteTeam(ctx context.Context, teamID int64) error {
	c.deletedTeam = true
	return nil
}
