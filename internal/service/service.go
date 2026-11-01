package service

import (
	"context"

	"github.com/ischenyu/campus-go/internal/repository"
	"github.com/ischenyu/campus-go/pkg/jwt"
	"github.com/ischenyu/campus-go/pkg/log"
	"github.com/ischenyu/campus-go/pkg/sid"
)

// SuperAdminID 超级管理员 ID（与 nunu 的防呆设计保持一致）。
const SuperAdminID uint = 1

// MaxBatchDeleteSize 单次批量删除的最大条数，防止超大请求。
const MaxBatchDeleteSize = 500

type Service struct {
	logger          *log.Logger
	sid             *sid.Sid
	jwt             *jwt.JWT
	tm              repository.Transaction
	classRepository repository.ClassRepository
}

func NewService(
	tm repository.Transaction,
	logger *log.Logger,
	sid *sid.Sid,
	jwt *jwt.JWT,
	classRepository repository.ClassRepository,
) *Service {
	return &Service{
		logger:          logger,
		sid:             sid,
		jwt:             jwt,
		tm:              tm,
		classRepository: classRepository,
	}
}

// ResolveClassScope 计算当前管理员可见的班级范围。
func (s *Service) ResolveClassScope(ctx context.Context, uid uint) (repository.ClassScope, error) {
	if uid == SuperAdminID {
		return repository.ClassScope{All: true}, nil
	}
	ids, err := s.classRepository.GetAdminClassIDs(ctx, uid)
	if err != nil {
		return repository.ClassScope{}, err
	}
	return repository.ClassScope{IDs: ids}, nil
}

// InScope 判断某个班级是否在当前用户的可见范围内。
func InScope(scope repository.ClassScope, classID uint) bool {
	if scope.All {
		return true
	}
	for _, id := range scope.IDs {
		if id == classID {
			return true
		}
	}
	return false
}
