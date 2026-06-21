package usecase

import (
	"context"
	"errors"
	"strings"

	"taskforge/internal/domain"
	"taskforge/internal/ports"
)

type TeamService struct {
	teams ports.TeamRepository
	users ports.UserRepository
	email ports.EmailSender
}

func NewTeamService(teams ports.TeamRepository, users ports.UserRepository, email ports.EmailSender) TeamService {
	return TeamService{teams: teams, users: users, email: email}
}

func (s TeamService) Create(ctx context.Context, userID int64, name string) (domain.Team, error) {
	name = strings.TrimSpace(name)
	if userID <= 0 || name == "" {
		return domain.Team{}, domain.ErrInvalidInput
	}
	return s.teams.CreateWithOwner(ctx, domain.Team{Name: name, CreatedBy: userID}, userID)
}

func (s TeamService) List(ctx context.Context, userID int64) ([]domain.Team, error) {
	if userID <= 0 {
		return nil, domain.ErrUnauthorized
	}
	return s.teams.ListByUser(ctx, userID)
}

func (s TeamService) Invite(ctx context.Context, actorID int64, teamID int64, email string, role domain.TeamRole) error {
	if actorID <= 0 || teamID <= 0 || domain.NormalizeEmail(email) == "" || !role.Valid() || role == domain.RoleOwner {
		return domain.ErrInvalidInput
	}
	actorRole, err := s.teams.GetMemberRole(ctx, teamID, actorID)
	if err != nil {
		return err
	}
	if !actorRole.CanInvite() {
		return domain.ErrForbidden
	}
	user, err := s.users.FindByEmail(ctx, domain.NormalizeEmail(email))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrInvalidInput
		}
		return err
	}
	if err := s.teams.AddMember(ctx, teamID, user.ID, role); err != nil {
		return err
	}
	return s.email.SendInvite(ctx, user.Email, "")
}
