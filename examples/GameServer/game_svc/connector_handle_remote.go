package game_svc

import (
	"context"
	pitaya "ricebean/pkg"
	"ricebean/pkg/component"
	"ricebean/z_tools/ProtoToCS/Protocal/pbs"
)

type ConnectorRemoteHandle struct {
	component.Base
	app pitaya.Pitaya
}

func NewConnectorRemoteHandle(app pitaya.Pitaya) *ConnectorRemoteHandle {
	t := &ConnectorRemoteHandle{app: app}
	return t
}
func (t *ConnectorRemoteHandle) Init() {

}
func (t *ConnectorRemoteHandle) AfterInit() {

}

// 登录网关每5秒心跳访问游戏服务器返回游戏状态信息
func (t *ConnectorRemoteHandle) GameServerHeartbeat(ctx context.Context, req *pbs.Net_Game_ServerHeartbeatReq) (*pbs.Net_Game_ServerHeartbeatRet, error) {

	info := &pbs.Base_Game_ServerInfo{}
	//1）基础标识（定位服务器）s
	info.ServerId = t.app.GetServerID() //服务器Id
	info.IpAddress = "127.0.0.1:1251"   //IP、Port（玩家接入地址）
	info.Version = 3                    //服务器版本号
	//2）负载核心指标（LB 真正决策用）
	info.OnlineUser = 4                                   //（当前在线玩家数）
	info.MaxUser = 10000                                  //（最大承载上限）
	info.OnlineConn = t.app.GetNumberOfConnectedClients() //（当前 TCP/WebSocket 连接数，含机器人 / 后台）SessionCount
	info.LoadScore = 0                                    //（可选：自定义负载评分 0~100，越高越忙）
	//3）系统资源（防止分到高负载、快炸的服）
	info.CpuPercent = 8  //（进程 CPU 使用率 %，不要整机）
	info.MemRSS = 9      //（进程物理内存 MB）
	info.MemPercent = 10 //（内存使用率 %）
	//4）状态与调度控制（直接决定能不能进人）
	info.Status = 11       //（0 = 正常 / 1 = 繁忙 / 2 = 爆满 / 3 = 维护 / 4 = 离线）
	info.AllowNewConn = 12 //（是否允许新连接）
	info.Weight = 13       //（权重，用于加权负载均衡）
	info.UpdateTime = 14   //（时间戳，超时判定失联）

	ret := &pbs.Net_Game_ServerHeartbeatRet{}
	ret.GameServerInfo = info
	return ret, nil
}
