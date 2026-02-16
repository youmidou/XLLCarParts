package game_room

/*
	房间角色

1:；
2:；
3:；
*/
type BaseRoomRole interface {
	Init() error
}

/*
	基础房间角色

1:主题房间信息；
2:所有房间角色公共的写在基类角色里;
*/
func NewBaseRoomRole(userId string) BaseRoomRole {
	t := &BaseRoomRoleImpl{userId: userId}
	return t
}

type BaseRoomRoleImpl struct {
	userId string
}

func (t *BaseRoomRoleImpl) Init() error {

	return nil
}
