package game_admin

import (
	"context"
	pitaya "ricebean/pkg"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/modules"
)

/*
admin 管理员
规则:
1:后台管理器;
*/
type AdminManager interface {
	interfaces.Module
}

func NewAdminManager(app pitaya.Pitaya) AdminManager {
	return &AdminManagerImpl{app: app}
}

type AdminManagerImpl struct {
	modules.ModuleBase
	app pitaya.Pitaya
}

func (t *AdminManagerImpl) Init() error {

	return nil
}

// 添加金币
func (t *AdminManagerImpl) AddCoins(ctx context.Context) error {

	return nil
}
