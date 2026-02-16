package log_svc

import (
	"context"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/z_tools/ProtoToCS/Protocal/pbs"
)

/*
	GameLogHandleRemote

游戏日志收集服务
说明:
1:各个子游戏服务器的 数据日志;
*/
type GameLogHandleRemote struct {
	component.Base
	app pitaya.Pitaya
}

func NewGameLogHandleRemote(app pitaya.Pitaya) *GameLogHandleRemote {
	t := &GameLogHandleRemote{app: app}
	return t

}
func (t *GameLogHandleRemote) Init() {

}

// 接收游戏服务器发送过来的日志收集
func (t *GameLogHandleRemote) GameCollectorLog(ctx context.Context, req *pbs.Net_Log_GameCollectorLogReq) (*pbs.Net_Log_GameCollectorLogRet, error) {

	ret := &pbs.Net_Log_GameCollectorLogRet{}

	return ret, nil
}
