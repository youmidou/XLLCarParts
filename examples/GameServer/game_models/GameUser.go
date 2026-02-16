package game_models

import (
	"context"
	"errors"
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
	pitaya "ricebean/pkg"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
	"sync"
	"sync/atomic"
	"time"
)

/*
	GameUser 游戏服务用户Impl

规则:
1:是game_models 是数据模型--供--modules(模块引用)
1:GameUser->DataGameUser->DBGameUser
1:被其它模块引用,自身只做数据模型存储不做逻辑操作，不引用其他模块，独立数据模块;
2:dbUser:用户表;
3:dbInbox:收件箱表;
*/
type GameUser struct {
	//mu sync.RWMutex
	//----todo-------------------------------------
	LastRidesSave time.Time // 上次存盘时间
	LastMysqlSave time.Time // 上次存盘时间
	IsDirty       int32     // 脏标记：0-洁净，1-需要存盘 (使用atomic保证线程安全)
	IsOnline      bool      //登录状态true:在线;false:离线;
	sync.RWMutex            // 保护实体内部字段并发
	LastActive    time.Time //最后活跃时间
	//------------------------------------------

	//UserId string // 用户唯一ID
	//Name         string                // 名字（唯一）
	sessionId    int64                 // 会话ID（唯一）
	dataGameUser *dbtable.DataGameUser //游戏用户数据

	ctx context.Context

	RoleModel *RoleModel
	ItemModel *ItemModel
}

// platName _def.PlatName, userId _def.UserID, gameName _def.GameName, netId _def.GSNetID,
func NewGameUser(dataGameUser *dbtable.DataGameUser) *GameUser {
	t := &GameUser{}
	t.dataGameUser = dataGameUser
	t.RoleModel = NewRoleModel(t, dataGameUser.DBRole)
	t.ItemModel = NewItemModel(t, dataGameUser.DBRole)

	t.IsOnline = true
	t.LastActive = time.Now()
	return t
}

// 上线--刷新状态
func (t *GameUser) UpdateStatus() {

	t.IsOnline = true
	t.LastActive = time.Now()
}

func (t *GameUser) SetBindContext(ctx context.Context) {
	t.ctx = ctx
	s := pitaya.GetSessionFromCtx(t.ctx)
	if s != nil {
		t.sessionId = s.ID()
		s.OnClose(func() {
			//关闭连接
			t.onTriggerOffline()
		})
	}
}

// 主动推送客户端
func (t *GameUser) Send(msgId int32, v interface{}) error {
	s := pitaya.GetSessionFromCtx(t.ctx)
	if s == nil {
		return errors.New("session is nil")
	}
	err := s.ResponseMID(t.ctx, msgId, v)
	return err
}

// 触发离线
func (t *GameUser) onTriggerOffline() {
	t.IsOnline = false
}

// 推送内部服务器
func (t *GameUser) Push(route string, v interface{}) error {
	s := pitaya.GetSessionFromCtx(t.ctx)
	if s == nil {
		return errors.New("session is nil")
	}
	err := s.Push(route, v)
	return err
}
func (t *GameUser) RemoteAddr() string {
	s := pitaya.GetSessionFromCtx(t.ctx)
	return s.RemoteAddr().String()
}

// 用户Id
func (t *GameUser) GetUserId() string {
	return t.dataGameUser.UserId
}

// GetSessionId 会话 ID，用于按 session 查用户
func (t *GameUser) GetSessionId() int64 {
	return t.sessionId
}
func (t *GameUser) GetNickName() string {
	return t.RoleModel.GetNickName()
}
func (t *GameUser) GetGameId() string {
	return t.dataGameUser.GameId
}

// 获取用户信息
func (t *GameUser) GetUserInfo() *pb.Base_User_GameUserInfo {
	data := &pb.Base_User_GameUserInfo{}
	data.UserId = t.GetUserId()
	//角色信息
	data.RoleInfo = t.RoleModel.GetInfo()
	data.ItemInfo = t.ItemModel.GetInfo()
	return data
}

// 获取数据游戏用户
func (t *GameUser) GetDataGameUser() *dbtable.DataGameUser {

	t.ItemModel.GetInfo()
	return t.dataGameUser
}

// ----todo--------------------------------
// MarkDirty 标记数据已改变
func (t *GameUser) MarkDirty() {
	atomic.StoreInt32(&t.IsDirty, 1)
}

// Reset 重置实体（用于对象池复用）
func (t *GameUser) Reset() {
	t.Lock()
	defer t.Unlock()
	t.Destroy()
	t.IsOnline = false
	atomic.StoreInt32(&t.IsDirty, 0)
}
func (t *GameUser) Destroy() {

}

//------------------------------------
