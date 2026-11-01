package server

import (
	"context"
	"time"

	"github.com/go-co-op/gocron"
	"go.uber.org/zap"
	"github.com/ischenyu/campus-go/internal/task"
	"github.com/ischenyu/campus-go/pkg/log"
)

type TaskServer struct {
	log              *log.Logger
	scheduler        *gocron.Scheduler
	weeklyReportTask task.WeeklyReportTask
}

func NewTaskServer(
	log *log.Logger,
	weeklyReportTask task.WeeklyReportTask,
) *TaskServer {
	return &TaskServer{
		log:              log,
		weeklyReportTask: weeklyReportTask,
	}
}

func (t *TaskServer) Start(ctx context.Context) error {
	gocron.SetPanicHandler(func(jobName string, recoverData interface{}) {
		t.log.Error("TaskServer Panic", zap.String("job", jobName), zap.Any("recover", recoverData))
	})

	// 使用本地时区，保证「每周一 08:00」按服务器所在时区执行。
	t.scheduler = gocron.NewScheduler(time.Local)

	// 每周一 08:00 自动生成上周的学生情况周报（晚自习出勤 + 扣分统计）。
	_, err := t.scheduler.CronWithSeconds("0 0 8 * * 1").Do(func() {
		if err := t.weeklyReportTask.GenerateLastWeek(context.Background()); err != nil {
			t.log.Error("GenerateWeeklyReport error", zap.Error(err))
		}
	})
	if err != nil {
		t.log.Error("WeeklyReport cron error", zap.Error(err))
	}

	// 启动时补生成缺失的上周周报（已存在则跳过，避免遗漏）。
	go func() {
		if err := t.weeklyReportTask.GenerateLastWeek(context.Background()); err != nil {
			t.log.Error("GenerateWeeklyReport on startup error", zap.Error(err))
		}
	}()

	t.scheduler.StartBlocking()
	return nil
}

func (t *TaskServer) Stop(ctx context.Context) error {
	if t.scheduler != nil {
		t.scheduler.Stop()
	}
	t.log.Info("TaskServer stop...")
	return nil
}
