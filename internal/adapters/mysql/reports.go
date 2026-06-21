package mysql

import (
	"context"
	"database/sql"
	"time"

	"taskforge/internal/domain"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) ReportRepository {
	return ReportRepository{db: db}
}

func (r ReportRepository) TeamSummaryDoneLast7(ctx context.Context) ([]domain.TeamSummary, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			t.id,
			t.name,
			COUNT(DISTINCT tm.user_id) AS members_count,
			COUNT(DISTINCT CASE
				WHEN task.status = 'done' AND task.completed_at >= NOW() - INTERVAL 7 DAY THEN task.id
			END) AS done_last_7_days
		FROM teams t
		LEFT JOIN team_members tm ON tm.team_id = t.id
		LEFT JOIN tasks task ON task.team_id = t.id
		GROUP BY t.id, t.name
		ORDER BY t.name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.TeamSummary
	for rows.Next() {
		var item domain.TeamSummary
		if err := rows.Scan(&item.TeamID, &item.TeamName, &item.MembersCount, &item.DoneLast7Days); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r ReportRepository) TopCreatorsByTeam(ctx context.Context, month time.Time) ([]domain.TopCreator, error) {
	start := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	rows, err := r.db.QueryContext(ctx, `
		WITH ranked AS (
			SELECT
				t.team_id,
				team.name AS team_name,
				t.created_by AS user_id,
				u.name AS user_name,
				COUNT(*) AS tasks_created,
				DENSE_RANK() OVER (PARTITION BY t.team_id ORDER BY COUNT(*) DESC, t.created_by ASC) AS creator_rank
			FROM tasks t
			INNER JOIN teams team ON team.id = t.team_id
			INNER JOIN users u ON u.id = t.created_by
			WHERE t.created_at >= ? AND t.created_at < ?
			GROUP BY t.team_id, team.name, t.created_by, u.name
		)
		SELECT team_id, team_name, user_id, user_name, tasks_created, creator_rank
		FROM ranked
		WHERE creator_rank <= 3
		ORDER BY team_name ASC, creator_rank ASC, user_name ASC`, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.TopCreator
	for rows.Next() {
		var item domain.TopCreator
		if err := rows.Scan(&item.TeamID, &item.TeamName, &item.UserID, &item.UserName, &item.TasksCreated, &item.Rank); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r ReportRepository) InvalidAssignees(ctx context.Context) ([]domain.InvalidAssigneeTask, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT task.id, task.team_id, team.name, task.assignee_id, u.email, task.title
		FROM tasks task
		INNER JOIN teams team ON team.id = task.team_id
		INNER JOIN users u ON u.id = task.assignee_id
		LEFT JOIN team_members tm ON tm.team_id = task.team_id AND tm.user_id = task.assignee_id
		WHERE task.assignee_id IS NOT NULL AND tm.user_id IS NULL
		ORDER BY task.id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.InvalidAssigneeTask
	for rows.Next() {
		var item domain.InvalidAssigneeTask
		if err := rows.Scan(&item.TaskID, &item.TeamID, &item.TeamName, &item.AssigneeID, &item.Email, &item.Title); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
