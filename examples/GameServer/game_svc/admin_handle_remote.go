package game_svc

import (
	"context"
	"ricebean/examples/GameServer/game_include"
	"ricebean/examples/GameServer/game_models"
	"ricebean/examples/GameServer/game_modules/game_activity"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/z_tools/ProtoToCS/Protocal/pb_admin"
)

type AdminRemoteHandle struct {
	component.Base
	app pitaya.Pitaya

	UserManager     game_models.GameUserManager
	activityManager game_activity.ActivityManager
	LoginManager    game_include.LoginManager
}

func NewAdminRemoteHandle(app pitaya.Pitaya) *AdminRemoteHandle {
	t := &AdminRemoteHandle{app: app}
	return t

}
func (t *AdminRemoteHandle) Init() {

	t.UserManager = t.app.GetModule(_def.GameUserManager).(game_models.GameUserManager)
	t.LoginManager = t.app.GetModule(_def.LoginManager).(game_include.LoginManager)
	t.activityManager = t.app.GetModule(_def.AdminManager).(game_activity.ActivityManager)
}

// 获取游戏服务器基本信息
func (t *AdminRemoteHandle) GetGameInfo(ctx context.Context, req *pb_admin.Net_Admin_GetGameInfoReq) *pb_admin.Net_Admin_GetGameInfoRet {

	ret := &pb_admin.Net_Admin_GetGameInfoRet{}
	info := &pb_admin.Base_Admin_GameInfo{}
	info.GameId = t.app.GetServerID()                          //游戏服务器Id
	info.AreaId = 1                                            //区Id
	info.AreaName = "一区"                                       //区名字
	info.GameUserNum = t.UserManager.GetOnlineCount()          //游戏用户数量
	info.TotalConnectNum = t.app.GetNumberOfConnectedClients() //当前游戏总链接数
	ret.GameInfo = info
	return ret
}

/*
// 添加金币
func (t *AdminRemoteHandle) AddCoins(ctx context.Context) error {

	return nil
}*/

// 用户添加货币
func (t *AdminRemoteHandle) UserAddCurrency(ctx context.Context, req *pb_admin.Net_Admin_UserAddCurrencyReq) *pb_admin.Net_Admin_UserAddCurrencyRet {

	resp := &pb_admin.Net_Admin_UserAddCurrencyRet{}
	return resp
}
