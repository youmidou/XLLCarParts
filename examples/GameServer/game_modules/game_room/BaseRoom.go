package game_room

import "ricebean/z_tools/ProtoToCS/Protocal/pb"

type CfgRoomInfo struct {
	RoomId           int32  //房间Id Room number
	RoomName         string //房间名字
	LowestCoinsLimit int32  //最低金币限制
	IsOpen           int32  //1:打开;0:关闭;
}

/*
	房间基本信息

1:；
2:；
3:；
*/
type BaseRoom interface {
	Init() error

	JoinRoom(userId string) error  //进入房间
	LeaveRoom(userId string) error //离开房间
	GetRoomInfo()                  //基础房间信息
	DissolveRoom()                 //申请解散房间

}

/*
	基础房间

1:不同房间的基础继承类；
2:所有房间公共的写在基类里；
*/
func NewBaseRoom(userId string, RoomNumber int32, cfgRoomInfo *pb.Base_Room_CfgRoomInfo) BaseRoom {
	t := &BaseRoomImpl{homeownerId: userId, RoomNumber: RoomNumber, cfgRoomInfo: cfgRoomInfo}
	//t.roomInfo = roomInfo
	return t
}

type BaseRoomImpl struct {
	cfg         *CfgRoomInfo
	roomId      int32  //房间Id
	homeownerId string //房主
	RoomNumber  int32
	//roomInfo    *pb.Base_Game_Room_RoomInfo
	cfgRoomInfo *pb.Base_Room_CfgRoomInfo
}

func (t *BaseRoomImpl) Init() error {

	return nil
}

// 角色进入房间
func (t *BaseRoomImpl) JoinRoom(userId string) error {

	return nil
}

// 角色离开房间
func (t *BaseRoomImpl) LeaveRoom(userId string) error {

	return nil
}

// 返回--主题房间信息
func (t *BaseRoomImpl) GetRoomInfo() {

}

// 申请解散房间
func (t *BaseRoomImpl) DissolveRoom() {

}

func (t *BaseRoomImpl) OnDestroy() {

}
