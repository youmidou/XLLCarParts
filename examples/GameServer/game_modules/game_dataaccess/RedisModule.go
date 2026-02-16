package game_dataaccess

import (
	"fmt"
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
	"ricebean/pkg/framework/utils/sys_json"
	"ricebean/pkg/framework/ymd_dataaccess"
	"time"
)

func NewRedisModule(dataAccess ymd_dataaccess.YmdDataAccessBase) *RedisModule {
	t := &RedisModule{dataAccess: dataAccess}
	return t
}

type RedisModule struct {
	dataAccess ymd_dataaccess.YmdDataAccessBase
}

// 获取游戏角色信息
func (t *RedisModule) GetDataGameUser(userId string) (*dbtable.DataGameUser, error) {
	key := fmt.Sprintf("gameuser:%s", userId)
	dbGameUser := &dbtable.DataGameUser{}
	dbGameUserStr, err := t.dataAccess.GetRedisClient().Get(key)
	if err != nil {
		return nil, err
	}
	if dbGameUserStr == "" {
		return nil, nil
	}
	err = sys_json.UnmarshalFromString(dbGameUserStr, dbGameUser)
	if err != nil {
		return nil, err
	}
	return dbGameUser, nil
}

// 保存游戏角色信息（存为 JSON 字符串，与 GetDataGameUser 的读法一致）
func (t *RedisModule) SaveDataGameUser(dbGameUser *dbtable.DataGameUser) error {
	userId := dbGameUser.UserId
	key := fmt.Sprintf("gameuser:%s", userId)
	jsonStr, err := sys_json.MarshalToString(dbGameUser)
	if err != nil {
		return err
	}
	// 有效期 5 天
	err = t.dataAccess.GetRedisClient().Set(key, jsonStr, 5*24*time.Hour)
	if err != nil {
		return err
	}
	return nil
}
