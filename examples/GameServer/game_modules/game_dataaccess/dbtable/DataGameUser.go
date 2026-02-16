package dbtable

import "time"

/*
	游戏服务器用户初始化数据

规则：
1:；
2:；
3:；
*/
func NewDataGameUser(userId string) *DataGameUser {
	t := &DataGameUser{}
	t.UserId = userId
	//DBGameUser--角色信息----
	t.DBRole = &DBRole{}
	t.DBRole.UserId = userId
	t.DBRole.NickName = "user:" + userId
	t.DBRole.Level = 1
	t.DBRole.FirstLogin = time.Now()
	t.DBRole.LastLogin = time.Now()

	//收件信息
	t.DBInbox = &DBInbox{}
	t.DBInbox.UserId = userId

	return t
}

/*
	游戏玩家数据

added by yh @ 2025/08/26 00:44
用途：
1:存储rides的GameUser的数据结构对象 DataGameUserId%s
2:存储mysql的GameUser的表集合
规则:
1:
2:dbUser:用户表;
3:dbInbox:收件箱表;
*/
type DataGameUser struct {
	UserId     string   //用户Id
	GameId     string   //最后登录的游戏服务器Id; "":代表没有游戏服务器缓存数据;
	UserName   string   //用户名字
	PlatformId string   //来自哪个平台
	DBRole     *DBRole  //角色信息
	DBInbox    *DBInbox //收件箱

}
