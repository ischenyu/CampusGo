package task

import (
	"context"

	"github.com/ischenyu/campus-go/internal/service"
)

type WeeklyReportTask interface {
	GenerateLastWeek(ctx context.Context) error
}

func NewWeeklyReportTask(task *Task, weeklyReportService service.WeeklyReportService) WeeklyReportTask {
	return &weeklyReportTask{
		Task:                task,
		weeklyReportService: weeklyReportService,
	}
}

type weeklyReportTask struct {
	*Task
	weeklyReportService service.WeeklyReportService
}

func (t *weeklyReportTask) GenerateLastWeek(ctx context.Context) error {
	report, err := t.weeklyReportService.Generate(ctx, service.SuperAdminID, "", false)
	if err != nil {
		return err
	}
	t.logger.Sugar().Infof("weekly report generated: %s (%s ~ %s)", report.Title, report.PeriodStart, report.PeriodEnd)
	return nil
}
