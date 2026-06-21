package mysql

import (
	"context"
	"database/sql"

	"taskforge/internal/domain"
)

type TeamRepository struct {
	db *sql.DB
}

func NewTeamRepository(db *sql.DB) TeamRepository {
	return TeamRepository{db: db}
}

func (r TeamRepository) CreateWithOwner(ctx context.Context, team domain.Team, ownerID int64) (domain.Team, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Team{}, err
	}
	defer rollbackUnlessCommitted(tx)

	result, err := tx.ExecContext(ctx, `INSERT INTO teams (name, created_by) VALUES (?, ?)`, team.Name, ownerID)
	if err != nil {
		return domain.Team{}, normalizeWriteError(err)
	}
	teamID, err := result.LastInsertId()
	if err != nil {
		return domain.Team{}, err
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO team_members (team_id, user_id, role) VALUES (?, ?, ?)`,
		teamID, ownerID, domain.RoleOwner,
	); err != nil {
		return domain.Team{}, normalizeWriteError(err)
	}
	if err := tx.Commit(); err != nil {
		return domain.Team{}, err
	}
	team.ID = teamID
	team.CreatedBy = ownerID
	team.Role = domain.RoleOwner
	return team, nil
}

func (r TeamRepository) ListByUser(ctx context.Context, userID int64) ([]domain.Team, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.name, t.created_by, tm.role, t.created_at
		FROM teams t
		INNER JOIN team_members tm ON tm.team_id = t.id
		WHERE tm.user_id = ?
		ORDER BY t.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var teams []domain.Team
	for rows.Next() {
		var team domain.Team
		if err := rows.Scan(&team.ID, &team.Name, &team.CreatedBy, &team.Role, &team.CreatedAt); err != nil {
			return nil, err
		}
		teams = append(teams, team)
	}
	return teams, rows.Err()
}

func (r TeamRepository) AddMember(ctx context.Context, teamID int64, userID int64, role domain.TeamRole) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO team_members (team_id, user_id, role)
		VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE role = VALUES(role)`,
		teamID, userID, role,
	)
	return normalizeWriteError(err)
}

func (r TeamRepository) GetMemberRole(ctx context.Context, teamID int64, userID int64) (domain.TeamRole, error) {
	var role domain.TeamRole
	err := r.db.QueryRowContext(ctx, `
		SELECT role FROM team_members WHERE team_id = ? AND user_id = ?`,
		teamID, userID,
	).Scan(&role)
	return role, mapError(err)
}

func (r TeamRepository) IsMember(ctx context.Context, teamID int64, userID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM team_members WHERE team_id = ? AND user_id = ?)`,
		teamID, userID,
	).Scan(&exists)
	return exists, err
}

func rollbackUnlessCommitted(tx *sql.Tx) {
	_ = tx.Rollback()
}
