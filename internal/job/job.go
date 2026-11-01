package job

import (
	"github.com/ischenyu/campus-go/internal/repository"
	"github.com/ischenyu/campus-go/pkg/jwt"
	"github.com/ischenyu/campus-go/pkg/log"
	"github.com/ischenyu/campus-go/pkg/sid"
)

type Job struct {
	logger *log.Logger
	sid    *sid.Sid
	jwt    *jwt.JWT
	tm     repository.Transaction
}

func NewJob(
	tm repository.Transaction,
	logger *log.Logger,
	sid *sid.Sid,
) *Job {
	return &Job{
		logger: logger,
		sid:    sid,
		tm:     tm,
	}
}
