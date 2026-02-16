package game_activity

import (
	pitaya "ricebean/pkg"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/modules"
)

/*
	活动管理器接口

规则：
1:；
2:；
ssss
*/
type ActivityManager interface {
	interfaces.Module
	//AddUser(ctx context.Context)
}

func NewActivityManager(app pitaya.Pitaya) ActivityManager {

	return &ActivityManagerImpl{app: app}
}

/*
	活动管理器

规则：
1:；
2:；
ssss
*/
type ActivityManagerImpl struct {
	modules.ModuleBase
	app pitaya.Pitaya
}

func (a *ActivityManagerImpl) Init() error {

	return nil
}
