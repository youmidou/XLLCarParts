package game_room

import (
	"context"
	"ricebean/examples/GameServer/game_include"
	"ricebean/examples/GameServer/game_modules/game_dataaccess"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/cluster"
	"ricebean/pkg/modules"
	"ricebean/pkg/route"
)

func NewRoomManager(app pitaya.Pitaya) game_include.RoomManager {
	return &RoomManagerImpl{app: app}
}

/*
	主题房间管理器

author:yh 2025.07.22
规则
1:负责所有子游戏房间都在这里管理
2:统一管理所有房间;
*/
type RoomManagerImpl struct {
	modules.ModuleBase
	app               pitaya.Pitaya
	DataAccessManager game_dataaccess.DataAccessManager
}

func (t *RoomManagerImpl) Init() error {
	t.DataAccessManager = t.app.GetModule(_def.DataAccessManager).(game_dataaccess.DataAccessManager)
	return nil
}
func (t *RoomManagerImpl) AfterInit() {

}

// 获取主题列表
func (t *RoomManagerImpl) GetThemeList() interface{} {

	return nil
}

// -----子节点服务-负载均衡------为了节约部署成本和物理机--我们可以将room服务运行在同一个进程多开进程进行集群调度-----------------
func (t *RoomManagerImpl) setChildNodeRoomServerLoadBalancing() {
	logger := pitaya.GetDefaultLoggerFromCtx(context.Background())
	//---------------负载均衡-子节点Room进程服务器--------------------------------------------------------
	err := t.app.AddRoute("Room", func(
		ctx context.Context,
		route *route.Route,
		payload []byte,
		servers map[string]*cluster.Server,
	) (*cluster.Server, error) {
		// will return the first server
		for k := range servers {
			return servers[k], nil
		}
		return nil, nil
	})

	if err != nil {
		logger.Error("ChildNodeRoomServerLoadBalancing--> adding route err:%s\n", err.Error())
	}
}

/*
// 创建用户
func (t *RoomManagerImpl) EnterRoom(ctx context.Context) (*pb.Net_Room_EnterRoomRet, error) {
	logger := pitaya.GetDefaultLoggerFromCtx(ctx)
	logger.Info("EnterRoom")
	//routeStr := message.GetRouteByMsgId(int32(pb.Cmd_Room_EnterRoom))
	req := &pb.Net_Room_EnterRoomReq{}
	req.TaskId = 333
	ret := &pb.Net_Room_EnterRoomRet{}

	err := t.app.RPC(ctx, "Room.Room.EnterRoom", ret, req)
	if err != nil {
		logger.Error(fmt.Sprintf("请求失败 Room.Room.EnterRoom 失败 %s", err))
		return ret, err
	}
	return ret, nil
}

// 离开房间
func (t *RoomManagerImpl) LeaveRoom(ctx context.Context, req *pb.Net_Room_LeaveRoomReq) (*pb.Net_Room_LeaveRoomRet, error) {
	ret := &pb.Net_Room_LeaveRoomRet{}
	logger := pitaya.GetDefaultLoggerFromCtx(context.Background())
	err := t.app.RPC(ctx, "Room.Room.LeaveRoom", ret, req)
	if err != nil {
		logger.Error(fmt.Sprintf("<UNK> Room.Room.LeaveRoom <UNK> %s", err))
		return nil, err
	}

	gameId := "game_id"
	err = t.app.RPCTo(ctx, gameId, "Room.Room.LeaveRoom", ret, req)
	if err != nil {
		logger.Error(fmt.Sprintf("<UNK> Room.Room.LeaveRoom <UNK> %s", err))
	}
	return ret, nil
}

// 离开房间
func (t *RoomManagerImpl) GetRoomInfo(ctx context.Context, req *pb.Net_Room_GetRoomInfoReq) (*pb.Net_Room_GetRoomInfoRet, error) {
	ret := &pb.Net_Room_GetRoomInfoRet{}

	return ret, nil
}
*/
