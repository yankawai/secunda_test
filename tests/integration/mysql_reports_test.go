//go:build integration

package integration

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	mysqlrepo "taskforge/internal/adapters/mysql"
)

func TestReportRepositoryQueries(t *testing.T) {
	ctx := context.Background()
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "mysql:8.4",
			ExposedPorts: []string{"3306/tcp"},
			Env: map[string]string{
				"MYSQL_DATABASE":      "taskforge",
				"MYSQL_USER":          "taskforge",
				"MYSQL_PASSWORD":      "taskforge",
				"MYSQL_ROOT_PASSWORD": "root",
			},
			WaitingFor: wait.ForLog("ready for connections").WithOccurrence(2).WithStartupTimeout(2 * time.Minute),
		},
		Started: true,
	})
	if err != nil {
		t.Fatalf("start mysql: %v", err)
	}
	defer func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			t.Fatalf("terminate mysql: %v", err)
		}
	}()

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("host: %v", err)
	}
	port, err := container.MappedPort(ctx, "3306")
	if err != nil {
		t.Fatalf("port: %v", err)
	}
	dsn := "taskforge:taskforge@tcp(" + host + ":" + port.Port() + ")/taskforge?parseTime=true&multiStatements=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	migrationPath := filepath.Join("..", "..", "migrations", "001_init.sql")
	migration, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if _, err := db.ExecContext(ctx, string(migration)); err != nil {
		t.Fatalf("apply migration: %v", err)
	}
	seed := strings.Join([]string{
		"INSERT INTO users (id, email, password_hash, name) VALUES (1, 'a@example.com', 'x', 'Alice'), (2, 'b@example.com', 'x', 'Bob')",
		"INSERT INTO teams (id, name, created_by) VALUES (1, 'Core', 1)",
		"INSERT INTO team_members (team_id, user_id, role) VALUES (1, 1, 'owner'), (1, 2, 'member')",
		"INSERT INTO tasks (id, team_id, title, description, status, assignee_id, created_by, completed_at) VALUES (1, 1, 'Done', '', 'done', 2, 1, NOW()), (2, 1, 'Todo', '', 'todo', 1, 2, NULL)",
	}, ";")
	if _, err := db.ExecContext(ctx, seed); err != nil {
		t.Fatalf("seed: %v", err)
	}

	reports := mysqlrepo.NewReportRepository(db)
	summary, err := reports.TeamSummaryDoneLast7(ctx)
	if err != nil {
		t.Fatalf("team summary: %v", err)
	}
	if len(summary) != 1 || summary[0].MembersCount != 2 || summary[0].DoneLast7Days != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	top, err := reports.TopCreatorsByTeam(ctx, time.Now().UTC())
	if err != nil {
		t.Fatalf("top creators: %v", err)
	}
	if len(top) != 2 {
		t.Fatalf("unexpected top creators: %+v", top)
	}
}
