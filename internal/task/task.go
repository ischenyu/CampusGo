package task

import (
	"github.com/ischenyu/CampusGo/internal/repository"
	"github.com/ischenyu/CampusGo/pkg/jwt"
	"github.com/ischenyu/CampusGo/pkg/log"
	"github.com/ischenyu/CampusGo/pkg/sid"
)

type Task struct {
	logger *log.Logger
	sid    *sid.Sid
	jwt    *jwt.JWT
	tm     repository.Transaction
}

func NewTask(
	tm repository.Transaction,
	logger *log.Logger,
	sid *sid.Sid,
) *Task {
	return &Task{
		logger: logger,
		sid:    sid,
		tm:     tm,
	}
}
