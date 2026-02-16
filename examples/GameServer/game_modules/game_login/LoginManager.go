package game_login

import (
	"ricebean/examples/GameServer/game_include"
	"ricebean/examples/GameServer/game_models"
	"ricebean/examples/GameServer/game_modules/game_dataaccess"
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/modules"
)

/*
	游戏登录入口管理器 Entry

author:yh 2025.07.12
规则：
1:客户端传过来uuid进行账号登录 查询没有就创建 uuid:可以是客户端的唯一标识设备id
2:定时收集打印在线人数
3:;
2:注册用户
3:踢人
4:充值
*/
func NewLoginManager(app pitaya.Pitaya) game_include.LoginManager {
	return &LoginManagerImpl{app: app}
}

type LoginManagerImpl struct {
	modules.ModuleBase
	app               pitaya.Pitaya
	dataAccessManager game_dataaccess.DataAccessManager
	UserManager       game_models.GameUserManager
}

func (t *LoginManagerImpl) Init() error {
	t.dataAccessManager = t.app.GetModule(_def.DataAccessManager).(game_dataaccess.DataAccessManager)
	t.UserManager = t.app.GetModule(_def.GameUserManager).(game_models.GameUserManager)

	return nil
}

// 加载玩家 没有创建
func (t *LoginManagerImpl) LoadGameUser(userId string) *dbtable.DataGameUser {
	//TODO implement me
	dbGameUser, err := t.dataAccessManager.GetDataGameUser(userId)
	if err != nil {
		return nil
	}

	if dbGameUser == nil {
		//创建新用户数据
		dbGameUser = dbtable.NewDataGameUser(userId)
	}

	//user := game_models.NewGameUser(dbGameUser)
	//保存用户数据
	//t.dataAccessManager.SaveDataGameUser(user.GetDataGameUser(), true)

	return dbGameUser
}
