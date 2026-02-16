package dbtable

import "time"

/*
	游戏服务器用户数据

规则：
1:；
2:；
3:；
*/
func NewDataLoginUser(userId string) *DataLoginUser {
	t := &DataLoginUser{}
	t.UserId = userId
	//角色信息
	t.DBUser = &DBUser{}
	t.DBUser.UserId = userId
	t.DBUser.FirstLogin = time.Now()
	t.DBUser.LastLogin = time.Now()

	return t
}

/*
	游戏玩家数据

added by yh @ 2025/08/26 00:44
用途：
1:存储rides的GameUser的数据结构对象
2:存储mysql的GameUser的表集合
规则:
1:
2:dbUser:用户表;
3:dbInbox:收件箱表;
*/
type DataLoginUser struct {
	UserId string
	DBUser *DBUser
}
