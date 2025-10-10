package logic

import (
	"context"
	"fmt"
	"github.com/zeromicro/go-zero/core/logx"
	"github/lyr1cs/v0/oj-exam-backend/app/api/internal/distribute/load"
	"github/lyr1cs/v0/oj-exam-backend/app/api/internal/svc"
	"github/lyr1cs/v0/oj-exam-backend/app/api/internal/types"
	"github/lyr1cs/v0/oj-exam-backend/common/constm"
	"sync"
)

type ExamLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 开始考试
func NewExamLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExamLogic {
	return &ExamLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ExamLogic) Exam(req *types.StartRequest) (resp *types.StartResponse, err error) {
	// todo: add your logic here and delete this line

	userId, err := load.InitRedisService.FindUserByToken(req.Token)
	if err != nil {
		err = fmt.Errorf("二维码已过期")
		return
	}
	if userId == "" {
		err = fmt.Errorf("请输入正确的token")
		return
	}

	var mu sync.Mutex
	mu.Lock()
	examUser := load.FindExamUser(l.svcCtx.Config.DB.DataSource, userId)
	mu.Unlock()
	resp = &types.StartResponse{
		StudentID: userId,
		Account:   examUser.Account,
		Password:  examUser.Password,
	}
	return
}

func (l *ExamLogic) CheckStrategy() (constm.StrategyModel, error) {
	return l.svcCtx.Redis.GetStrategy(constm.STRATEGY_KEY)
}
func (l *ExamLogic) DoStrategy(userId string, model constm.StrategyModel) *constm.ExamUser {
	var examUser *constm.ExamUser
	if model == constm.DEFULT_RULE {
		examUser, _ = l.svcCtx.Rule.DoDefultRule(userId)
	}
	if model == constm.PRODUCT_RULE {
		examUser, _ = l.svcCtx.Rule.DoProductRule(userId)
	}
	return examUser
}
