package mysql

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	"taskforge/internal/domain"
)

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) TaskRepository {
	return TaskRepository{db: db}
}

func (r TaskRepository) Create(ctx context.Context, task domain.Task) (domain.Task, error) {
	completedAt := completedAtFor(task.Status)
	result, err := r.db.ExecContext(ctx, `
		INSERT INTO tasks (team_id, title, description, status, assignee_id, created_by, completed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		task.TeamID, task.Title, task.Description, task.Status, nullableInt64(task.AssigneeID), task.CreatedBy, completedAt,
	)
	if err != nil {
		return domain.Task{}, normalizeWriteError(err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return domain.Task{}, err
	}
	return r.GetByID(ctx, id)
}

func (r TaskRepository) GetByID(ctx context.Context, id int64) (domain.Task, error) {
	var task domain.Task
	var assignee sql.NullInt64
	var completedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT id, team_id, title, description, status, assignee_id, created_by, created_at, updated_at, completed_at
		FROM tasks
		WHERE id = ?`, id).Scan(
		&task.ID,
		&task.TeamID,
		&task.Title,
		&task.Description,
		&task.Status,
		&assignee,
		&task.CreatedBy,
		&task.CreatedAt,
		&task.UpdatedAt,
		&completedAt,
	)
	if err != nil {
		return domain.Task{}, mapError(err)
	}
	task.AssigneeID = int64PtrFromNull(assignee)
	if completedAt.Valid {
		task.CompletedAt = &completedAt.Time
	}
	return task, nil
}

func (r TaskRepository) List(ctx context.Context, filter domain.TaskFilter) ([]domain.Task, error) {
	query := `
		SELECT id, team_id, title, description, status, assignee_id, created_by, created_at, updated_at, completed_at
		FROM tasks
		WHERE team_id = ?`
	args := []any{filter.TeamID}
	if filter.Status != nil {
		query += " AND status = ?"
		args = append(args, *filter.Status)
	}
	if filter.AssigneeID != nil {
		query += " AND assignee_id = ?"
		args = append(args, *filter.AssigneeID)
	}
	query += " ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?"
	args = append(args, filter.PageSize, filter.Offset())

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []domain.Task
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (r TaskRepository) UpdateWithHistory(ctx context.Context, task domain.Task, changes []domain.TaskChange, changedBy int64) (domain.Task, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Task{}, err
	}
	defer rollbackUnlessCommitted(tx)

	completedAt := completedAtFor(task.Status)
	_, err = tx.ExecContext(ctx, `
		UPDATE tasks
		SET title = ?, description = ?, status = ?, assignee_id = ?, completed_at = ?
		WHERE id = ?`,
		task.Title, task.Description, task.Status, nullableInt64(task.AssigneeID), completedAt, task.ID,
	)
	if err != nil {
		return domain.Task{}, normalizeWriteError(err)
	}
	for _, change := range changes {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO task_history (task_id, changed_by, field_name, old_value, new_value)
			VALUES (?, ?, ?, ?, ?)`,
			task.ID, changedBy, change.FieldName, nullableString(change.OldValue), nullableString(change.NewValue),
		); err != nil {
			return domain.Task{}, normalizeWriteError(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.Task{}, err
	}
	return r.GetByID(ctx, task.ID)
}

func (r TaskRepository) History(ctx context.Context, taskID int64) ([]domain.TaskHistory, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, task_id, changed_by, field_name, old_value, new_value, created_at
		FROM task_history
		WHERE task_id = ?
		ORDER BY created_at DESC, id DESC`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []domain.TaskHistory
	for rows.Next() {
		var item domain.TaskHistory
		var oldValue sql.NullString
		var newValue sql.NullString
		if err := rows.Scan(&item.ID, &item.TaskID, &item.ChangedBy, &item.FieldName, &oldValue, &newValue, &item.CreatedAt); err != nil {
			return nil, err
		}
		item.OldValue = stringPtrFromNull(oldValue)
		item.NewValue = stringPtrFromNull(newValue)
		history = append(history, item)
	}
	return history, rows.Err()
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (domain.Task, error) {
	var task domain.Task
	var assignee sql.NullInt64
	var completedAt sql.NullTime
	if err := scanner.Scan(
		&task.ID,
		&task.TeamID,
		&task.Title,
		&task.Description,
		&task.Status,
		&assignee,
		&task.CreatedBy,
		&task.CreatedAt,
		&task.UpdatedAt,
		&completedAt,
	); err != nil {
		return domain.Task{}, err
	}
	task.AssigneeID = int64PtrFromNull(assignee)
	if completedAt.Valid {
		task.CompletedAt = &completedAt.Time
	}
	return task, nil
}

func completedAtFor(status domain.TaskStatus) any {
	if status == domain.TaskDone {
		return time.Now().UTC()
	}
	return nil
}

func nullableInt64(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func int64PtrFromNull(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}

func stringPtrFromNull(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func taskFilterCacheKey(filter domain.TaskFilter) string {
	parts := []string{
		"team", strconv.FormatInt(filter.TeamID, 10),
		"page", strconv.Itoa(filter.Page),
		"size", strconv.Itoa(filter.PageSize),
	}
	if filter.Status != nil {
		parts = append(parts, "status", string(*filter.Status))
	}
	if filter.AssigneeID != nil {
		parts = append(parts, "assignee", strconv.FormatInt(*filter.AssigneeID, 10))
	}
	return strings.Join(parts, ":")
}
