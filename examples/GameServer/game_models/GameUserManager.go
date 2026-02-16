package game_models

import (
	"fmt"
	"hash/fnv"
	"ricebean/examples/GameServer/game_modules/game_dataaccess"
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
	"ricebean/examples/_def"
	pitaya "ricebean/pkg"
	"ricebean/pkg/interfaces"
	"ricebean/pkg/logger"
	"ricebean/pkg/modules"
	"ricebean/pkg/timer"
	"sync"
	"sync/atomic"
	"time"
)

/*
GameUserManager 游戏用户管理器

职责：全局玩家存储，按 userId 主键增删改查。
场景：10 万在线、频繁添加 / 删除 / 修改 / 遍历；采用分片 map + 分片锁，降低锁竞争。
规则：同一 userId 重复添加视为覆盖，不报错。
*/
type GameUserManager interface {
	interfaces.Module

	AddGameUser(dbUser *dbtable.DataGameUser) *GameUser // 添加或覆盖玩家
	GetGameUserById(userId string) *GameUser            // 按 userId 查询
	RemoveGameUser(uid string)                          // 删除玩家（踢下线）
	//RemoveAllGameUser()                                 // 删除所有玩家
	//KickIdleUsers(timeout time.Duration)

	GetOnlineCount() int32 // 在线人数，O(1)
	SaveGameUser(user *GameUser, isMysql bool)
	Send(userId string, msgId int32, ret any) // 向该玩家推送消息
}

const ShardCount = 256 // 分片数量，抗住10w并发的核心

type GameUserManagerImpl struct {
	modules.ModuleBase
	shards [ShardCount]*userShard
	//userPool sync.Pool // 对象池：大幅减少10w人上下线带来的GC压力
	count             int32 // 在线总人数统计
	app               pitaya.Pitaya
	dataAccessManager game_dataaccess.DataAccessManager
	timer_1           *timer.Timer
	timer_2           *timer.Timer
}

type userShard struct {
	users map[string]*GameUser
	lock  sync.RWMutex
}

func NewGameUserManager(app pitaya.Pitaya) GameUserManager {
	t := &GameUserManagerImpl{
		/*
			userPool: sync.Pool{
				New: func() interface{} { return &GameUser{} },
			},
		*/
	}
	t.app = app

	for i := 0; i < ShardCount; i++ {
		t.shards[i] = &userShard{users: make(map[string]*GameUser)}
	}
	return t
}

func (t *GameUserManagerImpl) Init() error {
	t.dataAccessManager = t.app.GetModule(_def.DataAccessManager).(game_dataaccess.DataAccessManager)
	return nil
}
func (t *GameUserManagerImpl) AfterInit() {
	//踢掉超时离线玩家 对于 10 万个对象，每 1 分钟检测一次，超过 15 分钟不在线的用户彻底销毁。
	t.timer_1 = pitaya.NewTimer(30*time.Second, func() {
		logger.Log.Info("Kick out players who are offline due to timeout")
		t.KickIdleUsers(15 * 60 * time.Second) //超时15分钟的用户
	})
	/*
		主定时器： 1秒执行一次。
		Redis： 60秒保存一次。
		MySQL： 900秒（15分钟）保存一次。
		分片轮询： 每次只扫全服的一部分，确保每秒写入 MySQL 的人数在 100-200 人之间。
		这样你的服务器即便跑到 20 万人在线，MySQL 依然会像在“闲逛”一样轻松。
	*/
	t.PeriodicallySaveGameUsers()
}

func (t *GameUserManagerImpl) PeriodicallySaveGameUsers() {
	/*
		主定时器： 1秒执行一次。
		Redis： 60秒保存一次。
		MySQL： 900秒（15分钟）保存一次。
		分片轮询： 每次只扫全服的一部分，确保每秒写入 MySQL 的人数在 100-200 人之间。
		这样你的服务器即便跑到 20 万人在线，MySQL 依然会像在“闲逛”一样轻松。
	*/
	i := 0
	ridesTimeout := 60 * time.Second
	mysqlTimeout := 900 * time.Second //15*60*time.Second
	/*
	   4. 极端优化：利用 Redis 的批量操作
	   对于 10 万用户，建议不要一条一条 SET Redis，而是使用 Pipeline 或者 HMSET：

	   Pipeline：把 100 个玩家的数据打包发一次，减少网络 RTT 开销。

	   分服存储：Redis 的 Key 结构建议设计为 GameName:ServerID:User:UID。
	*/
	f := func(u *GameUser) bool {
		isRidesTimeout := time.Since(u.LastRidesSave) > ridesTimeout
		isMysqlTimeout := time.Since(u.LastMysqlSave) > mysqlTimeout
		if !isRidesTimeout || !isMysqlTimeout {
			return true
		}
		t.SaveGameUser(u, isMysqlTimeout)
		return true
	}
	//30 * time.Second 15*60*time.Second
	t.timer_2 = pitaya.NewTimer(1*time.Second, func() {
		if i >= ShardCount {
			i = 0
		}
		i++
		shard := t.shards[i]
		shard.lock.RLock()
		for _, user := range shard.users {
			if !f(user) { // 返回false则中断当前分片遍历
				break
			}
		}
		shard.lock.RUnlock()
	})

}
func (t *GameUserManagerImpl) SaveGameUser(u *GameUser, isMysqlSave bool) {
	data := u.GetDataGameUser()
	t.dataAccessManager.SaveDataGameUser(data, isMysqlSave)
}

// =============================================================================
// 分片与锁工具（避免死锁：按分片下标升序加锁、逆序解锁）
// =============================================================================

func shardIndex(uid string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(uid))
	return h.Sum32() % ShardCount
}

// 获取分片索引
func (t *GameUserManagerImpl) getShard(uid string) *userShard {
	return t.shards[shardIndex(uid)]
	//return m.shards[uid%ShardCount]
}

// --- 核心操作接口 ---

// 1. AddUser 登录或创建
func (t *GameUserManagerImpl) AddGameUser(dbUser *dbtable.DataGameUser) *GameUser {
	if dbUser == nil {
		return nil
	}
	uid := dbUser.UserId
	if uid == "" {
		return nil
	}
	shard := t.getShard(uid)
	shard.lock.Lock()
	defer shard.lock.Unlock()

	if user, ok := shard.users[uid]; ok {
		return user // 已存在直接返回
	}

	user := NewGameUser(dbUser)
	// 从对象池租借对象
	//user := m.userPool.Get().(*GameUser)
	//user.UID = uid
	//user.Name = name
	//user.IsOnline = true

	shard.users[uid] = user
	atomic.AddInt32(&t.count, 1)
	return user
}

// 2. GetGameUserById 获取（支持高并发读）
func (t *GameUserManagerImpl) GetGameUserById(uid string) *GameUser {
	shard := t.getShard(uid)
	shard.lock.RLock()
	defer shard.lock.RUnlock()
	u, ok := shard.users[uid]
	if !ok {
		return nil
	}
	return u
}

// 3. RemoveUser 离线处理
func (t *GameUserManagerImpl) RemoveGameUser(uid string) {
	shard := t.getShard(uid)
	shard.lock.Lock()

	if user, ok := shard.users[uid]; ok {
		// 这里可以处理存盘逻辑...
		delete(shard.users, uid)
		shard.lock.Unlock()

		// 归还对象池
		user.Reset()
		//m.userPool.Put(user)
		atomic.AddInt32(&t.count, -1)
	} else {
		shard.lock.Unlock()
	}
}
func (t *GameUserManagerImpl) RemoveAllGameUser() {

}

// 4. Traverse 遍历（用于全服广播或定时落库）
func (t *GameUserManagerImpl) Traverse(f func(*GameUser) bool) {
	for i := 0; i < ShardCount; i++ {
		shard := t.shards[i]
		shard.lock.RLock()
		for _, user := range shard.users {
			if !f(user) { // 返回false则中断当前分片遍历
				break
			}
		}
		shard.lock.RUnlock()
	}
}

// 5. GetOnlineCount 获取在线人数
func (t *GameUserManagerImpl) GetOnlineCount() int32 {
	return atomic.LoadInt32(&t.count)
}

// A. 异步存盘任务（解决频繁IO）
// 不要在修改用户属性时调数据库。启动一个后台协程：
func (t *GameUserManagerImpl) StartSaveTicker() {
	ticker := time.NewTicker(30 * time.Second)
	for range ticker.C {
		t.Traverse(func(u *GameUser) bool {
			if atomic.CompareAndSwapInt32(&u.IsDirty, 1, 0) {
				// 执行真正的数据库写入（推荐存入队列批量写）
				fmt.Printf("Saving user %s to DB...\n", u.GetUserId())
			}
			return true
		})
	}
}

// B. 僵尸对象清理（防止内存泄漏）
// 针对 Pitaya 断线后可能残留的对象：
func (t *GameUserManagerImpl) KickIdleUsers(timeout time.Duration) {
	t.Traverse(func(u *GameUser) bool {
		if time.Since(u.LastActive) > timeout {
			t.RemoveGameUser(u.GetUserId())
		}
		return true
	})
}

func (t *GameUserManagerImpl) BeforeShutdown() {
	t.timer_1.Stop()
	t.timer_2.Stop()
	//保存所有用户到rides 和mysql
}
func (t *GameUserManagerImpl) Shutdown() error {
	return nil
}

// 向该玩家推送消息
func (t *GameUserManagerImpl) Send(userId string, msgId int32, ret any) {
	u := t.GetGameUserById(userId)
	if u == nil {
		return
	}
	err := u.Send(msgId, ret)
	if err != nil {
		
	}
}

/*
// GameUser 玩家实体
type GameUser struct {
	UID   int64
	Name  string
	Level int32
	Exp   int64

	LastSave     time.Time // 上次存盘时间
	IsDirty      int32     // 脏标记：0-洁净，1-需要存盘 (使用atomic保证线程安全)
	IsActive     bool      // 激活状态
	sync.RWMutex           // 保护实体内部字段并发
	LastActive   time.Time //最后活跃时间
}

// MarkDirty 标记数据已改变
func (u *GameUser) MarkDirty() {
	atomic.StoreInt32(&u.IsDirty, 1)
}

// Reset 重置实体（用于对象池复用）
func (u *GameUser) Reset() {
	u.Lock()
	defer u.Unlock()
	u.UID = 0
	u.Name = ""
	u.Level = 0
	u.IsActive = false
	atomic.StoreInt32(&u.IsDirty, 0)
}
*/
