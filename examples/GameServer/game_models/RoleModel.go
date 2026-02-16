package game_models

import (
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
	"ricebean/z_tools/ProtoToCS/Protocal/pb"
)

func NewRoleModel(user *GameUser, dbRole *dbtable.DBRole) *RoleModel {
	t := &RoleModel{}
	t.user = user
	t.dbRole = dbRole
	return t
}

/*
	角色模型

规则
1:；
*/
type RoleModel struct {
	user   *GameUser
	dbRole *dbtable.DBRole
}

func (t *RoleModel) GetInfo() *pb.Base_User_RoleInfo {
	info := &pb.Base_User_RoleInfo{}

	return info
}

// -----------------------------------------------------
// 用户名称
func (t *RoleModel) GetNickName() string {
	return t.dbRole.NickName
}
func (t *RoleModel) SetNickName(nickName string) {
	t.dbRole.NickName = nickName
}

// 用户等级
func (t *RoleModel) GetLevel() int32 {
	return t.dbRole.Level
}
func (t *RoleModel) GetSceneID() int32 {
	return t.dbRole.SceneId
}

func (t *RoleModel) SetSceneId(sceneId int32) {
	t.dbRole.SceneId = sceneId
}

// 添加钻石
func (t *RoleModel) AddGems(delta int64) bool {
	//给用户加减金币，返回是否操作成功 tempCoins
	if t.dbRole.Gems+delta < 0 {
		return false
	} else {
		t.dbRole.Gems += int64(delta)
		return true
	}
}

// 获取金币
func (t *RoleModel) GetCoins() int64 {
	return t.dbRole.Coins
}

// 添加金币（delta 可为负表示扣除）
func (t *RoleModel) AddCoins(delta int64) bool {
	if t.dbRole.Coins+delta < 0 {
		return false
	}
	t.dbRole.Coins += delta
	return true
}
