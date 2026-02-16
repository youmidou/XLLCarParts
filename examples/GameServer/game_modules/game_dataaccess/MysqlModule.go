package game_dataaccess

import (
	"errors"
	"fmt"
	"ricebean/examples/GameServer/game_modules/game_dataaccess/dbtable"
	"ricebean/pkg/framework/ymd_dataaccess"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func NewMysqlModule(dataAccess ymd_dataaccess.YmdDataAccessBase) *MysqlModule {
	t := &MysqlModule{
		dataAccess: dataAccess,
	}
	return t
}

type MysqlModule struct {
	dataAccess ymd_dataaccess.YmdDataAccessBase
}

// 冲突列名，玩家多表均以 user_id 为主键
const _userIDColumn = "user_id"

// upsertItem 用于批量保存：多张表统一 upsert，新增表只需追加一项
type upsertItem struct {
	data interface{}
}

// 保存游戏用户数据：单事务内批量 upsert 多表，无则 INSERT 有则 UPDATE；新增表在 tablesToSave 里追加即可
func (t *MysqlModule) SaveDataGameUser(gameUser *dbtable.DataGameUser) error {
	if gameUser == nil {
		return errors.New("SaveDataGameUser: gameUser is nil")
	}
	db, err := t.dataAccess.GetMysqlClient().GetDB()
	if err != nil {
		return err
	}

	tablesToSave := []upsertItem{
		{data: gameUser.DBRole},
		{data: gameUser.DBInbox},
		// 后续玩家表在此追加，例如: {data: gameUser.DBXxx},
	}
	conflict := clause.OnConflict{Columns: []clause.Column{{Name: _userIDColumn}}, UpdateAll: true}

	return db.Transaction(func(tx *gorm.DB) error {
		for i, item := range tablesToSave {
			if item.data == nil {
				continue
			}
			if res := tx.Clauses(conflict).Create(item.data); res.Error != nil {
				return fmt.Errorf("SaveDataGameUser table[%d] fail: %w", i, res.Error)
			}
		}
		return nil
	})
}

// 在单事务内批量读取该玩家的多张表，组装为 *DataGameUser；无角色则视为无该用户
func (t *MysqlModule) GetDataGameUser(userId string) (*dbtable.DataGameUser, error) {
	if userId == "" {
		return nil, errors.New("GetDataGameUser: userId is empty")
	}
	db, err := t.dataAccess.GetMysqlClient().GetDB()
	if err != nil {
		return nil, err
	}

	var out *dbtable.DataGameUser
	err = db.Transaction(func(tx *gorm.DB) error {
		// 先查角色表，无角色则无该用户
		var role dbtable.DBRole
		res := tx.Where(_userIDColumn+" = ?", userId).First(&role)
		if res.Error != nil && !errors.Is(res.Error, gorm.ErrRecordNotFound) {
			return res.Error
		}
		if res.RowsAffected == 0 {
			out = nil
			return nil
		}

		// 再查收件箱等，允许不存在（未找到则 DBInbox 为 nil，与原先 GetDBInbox 行为一致）
		var inbox dbtable.DBInbox
		resInbox := tx.Where(_userIDColumn+" = ?", userId).First(&inbox)
		var inboxPtr *dbtable.DBInbox
		if resInbox.RowsAffected > 0 {
			inboxPtr = &inbox
		}

		out = &dbtable.DataGameUser{
			UserId:  userId,
			DBRole:  &role,
			DBInbox: inboxPtr,
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("GetDataGameUser(%s): %w", userId, err)
	}
	return out, nil
}

// 查询角色表
func (t *MysqlModule) GetDBRole(userId string) (*dbtable.DBRole, error) {
	dbSession, err := t.dataAccess.GetMysqlClient().GetDBSession()
	if err != nil {
		return nil, errors.New(fmt.Sprintf("MysqlModule->GetDBRole(userId:%s)-> fail err:%v\n", userId, err))
	}

	var targetTable dbtable.DBRole
	result := dbSession.Where("user_id = ?", userId).First(&targetTable)
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		dbSession.Rollback()
		return nil, result.Error
	} else if result.RowsAffected == 0 {
		dbSession.Commit()
		return nil, nil // 没有找到用户，返回 nil
	} else {
		dbSession.Commit()
		return &targetTable, nil
	}
}

// 查询收件箱
func (t *MysqlModule) GetDBInbox(userId string) (*dbtable.DBInbox, error) {
	dbSession, err := t.dataAccess.GetMysqlClient().GetDBSession()
	if err != nil {
		return nil, errors.New(fmt.Sprintf("MysqlModule->GetDBInbox(userId:%s)-> fail err:%v\n", userId, err))
	}

	var targetTable dbtable.DBInbox
	result := dbSession.Where("user_id = ?", userId).First(&targetTable)

	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		dbSession.Rollback()
		return nil, result.Error
	} else if result.RowsAffected == 0 {
		dbSession.Commit()
		return nil, nil // 没有找到用户，返回 nil
	} else {
		dbSession.Commit()
		return &targetTable, nil
	}
}
