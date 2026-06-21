package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"taskforge/internal/domain"
	"taskforge/internal/security"
)

func TestAuthServiceRegisterCreatesUserAndToken(t *testing.T) {
	users := newFakeUserStore()
	service := NewAuthService(users, security.NewPasswordHasher(4), security.NewTokenManager("test-secret", time.Hour))

	result, err := service.Register(context.Background(), RegisterInput{
		Email:    " USER@example.COM ",
		Password: "password123",
		Name:     "User",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	if result.User.Email != "user@example.com" {
		t.Fatalf("email was not normalized: %q", result.User.Email)
	}
	if result.Token == "" {
		t.Fatal("expected token")
	}
	if result.User.PasswordHash == "password123" {
		t.Fatal("password was not hashed")
	}
}

func TestAuthServiceLoginRejectsWrongPassword(t *testing.T) {
	users := newFakeUserStore()
	hasher := security.NewPasswordHasher(4)
	hash, err := hasher.Hash("password123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	users.byEmail["user@example.com"] = domain.User{ID: 1, Email: "user@example.com", PasswordHash: hash, Name: "User"}
	service := NewAuthService(users, hasher, security.NewTokenManager("test-secret", time.Hour))

	_, err = service.Login(context.Background(), "user@example.com", "wrong-password")

	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected unauthorized, got %v", err)
	}
}

func TestAuthServiceLoginRejectsUnknownUser(t *testing.T) {
	service := NewAuthService(newFakeUserStore(), security.NewPasswordHasher(4), security.NewTokenManager("test-secret", time.Hour))

	_, err := service.Login(context.Background(), "missing@example.com", "password123")

	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected unauthorized, got %v", err)
	}
}

func TestAuthServiceLoginReturnsToken(t *testing.T) {
	users := newFakeUserStore()
	hasher := security.NewPasswordHasher(4)
	hash, err := hasher.Hash("password123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	users.byEmail["user@example.com"] = domain.User{ID: 1, Email: "user@example.com", PasswordHash: hash, Name: "User"}
	service := NewAuthService(users, hasher, security.NewTokenManager("test-secret", time.Hour))

	result, err := service.Login(context.Background(), "USER@example.com", "password123")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if result.Token == "" || result.User.ID != 1 {
		t.Fatalf("unexpected login result: %+v", result)
	}
}

func TestAuthServiceRegisterValidatesInput(t *testing.T) {
	service := NewAuthService(newFakeUserStore(), security.NewPasswordHasher(4), security.NewTokenManager("test-secret", time.Hour))

	_, err := service.Register(context.Background(), RegisterInput{
		Email:    "user@example.com",
		Password: "short",
		Name:     "User",
	})

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestAuthServiceRegisterRejectsDuplicateEmail(t *testing.T) {
	users := newFakeUserStore()
	service := NewAuthService(users, security.NewPasswordHasher(4), security.NewTokenManager("test-secret", time.Hour))
	input := RegisterInput{Email: "user@example.com", Password: "password123", Name: "User"}
	if _, err := service.Register(context.Background(), input); err != nil {
		t.Fatalf("first register failed: %v", err)
	}

	_, err := service.Register(context.Background(), input)

	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
}

func TestTeamServiceCreateAndList(t *testing.T) {
	teams := &fakeTeamRepository{}
	service := NewTeamService(teams, newFakeUserStore(), &fakeEmailSender{})

	team, err := service.Create(context.Background(), 10, " Core ")
	if err != nil {
		t.Fatalf("create team failed: %v", err)
	}
	list, err := service.List(context.Background(), 10)
	if err != nil {
		t.Fatalf("list teams failed: %v", err)
	}

	if team.Name != "Core" || len(list) != 1 || list[0].Role != domain.RoleOwner {
		t.Fatalf("unexpected teams: created=%+v list=%+v", team, list)
	}
}

func TestTeamServiceCreateValidatesInput(t *testing.T) {
	service := NewTeamService(&fakeTeamRepository{}, newFakeUserStore(), &fakeEmailSender{})

	_, err := service.Create(context.Background(), 10, " ")

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTeamServiceListRejectsAnonymousUser(t *testing.T) {
	service := NewTeamService(&fakeTeamRepository{}, newFakeUserStore(), &fakeEmailSender{})

	_, err := service.List(context.Background(), 0)

	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected unauthorized, got %v", err)
	}
}

func TestTeamServiceInviteRequiresAdminOrOwner(t *testing.T) {
	users := newFakeUserStore()
	users.byEmail["member@example.com"] = domain.User{ID: 20, Email: "member@example.com", Name: "Member"}
	teams := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleMember},
	}}
	service := NewTeamService(teams, users, &fakeEmailSender{})

	err := service.Invite(context.Background(), 10, 1, "member@example.com", domain.RoleMember)

	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestTeamServiceInviteAddsMemberAndSendsEmail(t *testing.T) {
	users := newFakeUserStore()
	users.byEmail["member@example.com"] = domain.User{ID: 20, Email: "member@example.com", Name: "Member"}
	teams := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleAdmin},
	}}
	email := &fakeEmailSender{}
	service := NewTeamService(teams, users, email)

	err := service.Invite(context.Background(), 10, 1, "member@example.com", domain.RoleMember)
	if err != nil {
		t.Fatalf("invite failed: %v", err)
	}

	if teams.members[1][20] != domain.RoleMember {
		t.Fatalf("member was not added: %+v", teams.members)
	}
	if email.sentTo != "member@example.com" {
		t.Fatalf("email was not sent: %+v", email)
	}
}

func TestTeamServiceInviteRejectsInvalidRole(t *testing.T) {
	service := NewTeamService(&fakeTeamRepository{}, newFakeUserStore(), &fakeEmailSender{})

	err := service.Invite(context.Background(), 10, 1, "member@example.com", domain.RoleOwner)

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestTeamServiceInviteRejectsUnknownUser(t *testing.T) {
	teams := &fakeTeamRepository{members: map[int64]map[int64]domain.TeamRole{
		1: {10: domain.RoleOwner},
	}}
	service := NewTeamService(teams, newFakeUserStore(), &fakeEmailSender{})

	err := service.Invite(context.Background(), 10, 1, "missing@example.com", domain.RoleMember)

	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestReportServiceDelegatesToRepository(t *testing.T) {
	reports := &fakeReportRepository{
		summary: []domain.TeamSummary{{TeamID: 1, TeamName: "Core"}},
	}
	service := NewReportService(reports)

	summary, err := service.TeamSummaryDoneLast7(context.Background())
	if err != nil {
		t.Fatalf("summary failed: %v", err)
	}
	if len(summary) != 1 || summary[0].TeamName != "Core" {
		t.Fatalf("unexpected summary: %+v", summary)
	}
}

func TestReportServiceDelegatesAllQueries(t *testing.T) {
	reports := &fakeReportRepository{
		top:     []domain.TopCreator{{TeamID: 1, UserID: 10}},
		invalid: []domain.InvalidAssigneeTask{{TaskID: 7}},
	}
	service := NewReportService(reports)

	top, err := service.TopCreatorsByTeam(context.Background(), time.Now())
	if err != nil {
		t.Fatalf("top creators failed: %v", err)
	}
	invalid, err := service.InvalidAssignees(context.Background())
	if err != nil {
		t.Fatalf("invalid assignees failed: %v", err)
	}
	if len(top) != 1 || len(invalid) != 1 {
		t.Fatalf("unexpected report results: top=%+v invalid=%+v", top, invalid)
	}
}

type fakeUserStore struct {
	nextID  int64
	byID    map[int64]domain.User
	byEmail map[string]domain.User
}

func newFakeUserStore() *fakeUserStore {
	return &fakeUserStore{
		nextID:  1,
		byID:    make(map[int64]domain.User),
		byEmail: make(map[string]domain.User),
	}
}

func (s *fakeUserStore) Create(ctx context.Context, user domain.User) (domain.User, error) {
	if _, exists := s.byEmail[user.Email]; exists {
		return domain.User{}, domain.ErrConflict
	}
	user.ID = s.nextID
	s.nextID++
	s.byID[user.ID] = user
	s.byEmail[user.Email] = user
	return user, nil
}

func (s *fakeUserStore) FindByEmail(ctx context.Context, email string) (domain.User, error) {
	user, ok := s.byEmail[email]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

func (s *fakeUserStore) FindByID(ctx context.Context, id int64) (domain.User, error) {
	user, ok := s.byID[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return user, nil
}

type fakeEmailSender struct {
	sentTo string
}

func (s *fakeEmailSender) SendInvite(ctx context.Context, email string, teamName string) error {
	s.sentTo = email
	return nil
}

type fakeReportRepository struct {
	summary []domain.TeamSummary
	top     []domain.TopCreator
	invalid []domain.InvalidAssigneeTask
}

func (r *fakeReportRepository) TeamSummaryDoneLast7(ctx context.Context) ([]domain.TeamSummary, error) {
	return r.summary, nil
}

func (r *fakeReportRepository) TopCreatorsByTeam(ctx context.Context, month time.Time) ([]domain.TopCreator, error) {
	return r.top, nil
}

func (r *fakeReportRepository) InvalidAssignees(ctx context.Context) ([]domain.InvalidAssigneeTask, error) {
	return r.invalid, nil
}
