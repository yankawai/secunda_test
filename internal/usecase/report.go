package usecase

import (
	"context"
	"time"

	"taskforge/internal/domain"
	"taskforge/internal/ports"
)

type ReportService struct {
	reports ports.ReportRepository
}

func NewReportService(reports ports.ReportRepository) ReportService {
	return ReportService{reports: reports}
}

func (s ReportService) TeamSummaryDoneLast7(ctx context.Context) ([]domain.TeamSummary, error) {
	return s.reports.TeamSummaryDoneLast7(ctx)
}

func (s ReportService) TopCreatorsByTeam(ctx context.Context, month time.Time) ([]domain.TopCreator, error) {
	return s.reports.TopCreatorsByTeam(ctx, month)
}

func (s ReportService) InvalidAssignees(ctx context.Context) ([]domain.InvalidAssigneeTask, error) {
	return s.reports.InvalidAssignees(ctx)
}
