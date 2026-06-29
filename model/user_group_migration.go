package model

import (
	"fmt"

	"github.com/QuantumNous/new-api/common"
)

// MigrateToGroupID 迁移到分组 ID 模式
func MigrateToGroupID() error {
	common.SysLog("Starting migration to group ID mode...")

	// 1. 创建 user_groups 表
	if !DB.Migrator().HasTable(&UserGroup{}) {
		err := DB.AutoMigrate(&UserGroup{})
		if err != nil {
			return fmt.Errorf("failed to create user_groups table: %v", err)
		}
		common.SysLog("Created user_groups table")
	}

	// 2. 初始化默认分组
	err := InitDefaultUserGroups()
	if err != nil {
		return fmt.Errorf("failed to initialize default groups: %v", err)
	}

	// 3. 添加 group_id 列到 users 表（如果不存在）
	if !DB.Migrator().HasColumn(&User{}, "group_id") {
		err = DB.Migrator().AddColumn(&User{}, "group_id")
		if err != nil {
			return fmt.Errorf("failed to add group_id column: %v", err)
		}
		common.SysLog("Added group_id column to users table")
	}

	// 4. 迁移现有用户的分组数据
	err = migrateUserGroups()
	if err != nil {
		return fmt.Errorf("failed to migrate user groups: %v", err)
	}

	// 5. 添加外键索引（可选）
	if !DB.Migrator().HasIndex(&User{}, "idx_users_group_id") {
		err = DB.Migrator().CreateIndex(&User{}, "group_id")
		if err != nil {
			common.SysLog(fmt.Sprintf("Warning: failed to create index on group_id: %v", err))
		} else {
			common.SysLog("Created index on users.group_id")
		}
	}

	common.SysLog("Migration to group ID mode completed successfully")
	return nil
}

// migrateUserGroups 迁移用户分组数据
func migrateUserGroups() error {
	common.SysLog("Migrating user group data...")

	// 获取所有分组
	var groups []*UserGroup
	err := DB.Find(&groups).Error
	if err != nil {
		return err
	}

	// 创建名称到 ID 的映射
	groupNameToID := make(map[string]int)
	for _, group := range groups {
		groupNameToID[group.Name] = group.ID
	}

	// 获取所有需要迁移的用户（group_id 为 NULL 或 0）
	var users []User
	err = DB.Where("group_id IS NULL OR group_id = 0").Find(&users).Error
	if err != nil {
		return err
	}

	if len(users) == 0 {
		common.SysLog("No users to migrate")
		return nil
	}

	common.SysLog(fmt.Sprintf("Migrating %d users...", len(users)))

	// 迁移每个用户
	migratedCount := 0
	unmatchedCount := 0

	for _, user := range users {
		groupName := NormalizeUserGroupName(user.Group)
		// 查找对应的分组 ID
		groupID, exists := groupNameToID[groupName]
		if !exists {
			// 分组不存在，创建新分组
			newGroup := &UserGroup{
				Name:   groupName,
				Ratio:  1.0,
				Status: 1,
				Remark: fmt.Sprintf("自动创建自旧分组: %s", groupName),
			}
			err = DB.Create(newGroup).Error
			if err != nil {
				common.SysLog(fmt.Sprintf("Warning: failed to create group %s: %v", groupName, err))
				unmatchedCount++
				continue
			}
			groupID = newGroup.ID
			groupNameToID[groupName] = groupID
			common.SysLog(fmt.Sprintf("Created new group: %s (ID: %d)", groupName, groupID))
		}

		// 更新用户的 group_id
		err = DB.Model(&User{}).Where("id = ?", user.Id).Updates(map[string]interface{}{
			"group_id": groupID,
			"group":    groupName,
		}).Error
		if err != nil {
			common.SysLog(fmt.Sprintf("Warning: failed to update user %d: %v", user.Id, err))
			unmatchedCount++
			continue
		}

		migratedCount++
	}

	common.SysLog(fmt.Sprintf("Migration completed: %d users migrated, %d failed", migratedCount, unmatchedCount))
	return nil
}

// RollbackGroupIDMigration 回滚分组 ID 迁移（仅用于测试）
func RollbackGroupIDMigration() error {
	common.SysLog("Rolling back group ID migration...")

	// 注意：这会删除 user_groups 表和 group_id 列
	// 仅用于开发/测试环境

	// 1. 删除 group_id 列
	if DB.Migrator().HasColumn(&User{}, "group_id") {
		err := DB.Migrator().DropColumn(&User{}, "group_id")
		if err != nil {
			return fmt.Errorf("failed to drop group_id column: %v", err)
		}
		common.SysLog("Dropped group_id column from users table")
	}

	// 2. 删除 user_groups 表
	if DB.Migrator().HasTable(&UserGroup{}) {
		err := DB.Migrator().DropTable(&UserGroup{})
		if err != nil {
			return fmt.Errorf("failed to drop user_groups table: %v", err)
		}
		common.SysLog("Dropped user_groups table")
	}

	common.SysLog("Rollback completed")
	return nil
}

// VerifyGroupIDMigration 验证迁移结果
func VerifyGroupIDMigration() error {
	common.SysLog("Verifying group ID migration...")

	// 1. 检查表是否存在
	if !DB.Migrator().HasTable(&UserGroup{}) {
		return fmt.Errorf("user_groups table does not exist")
	}

	// 2. 检查列是否存在
	if !DB.Migrator().HasColumn(&User{}, "group_id") {
		return fmt.Errorf("group_id column does not exist in users table")
	}

	// 3. 检查是否有未迁移的用户
	var unmigrated int64
	err := DB.Model(&User{}).Where("group_id IS NULL OR group_id = 0").Count(&unmigrated).Error
	if err != nil {
		return fmt.Errorf("failed to count unmigrated users: %v", err)
	}

	if unmigrated > 0 {
		common.SysLog(fmt.Sprintf("Warning: %d users have not been migrated", unmigrated))
	}

	// 4. 检查分组完整性
	var totalUsers int64
	var usersWithValidGroup int64

	DB.Model(&User{}).Count(&totalUsers)
	DB.Model(&User{}).
		Joins("LEFT JOIN user_groups ON users.group_id = user_groups.id").
		Where("user_groups.id IS NOT NULL").
		Count(&usersWithValidGroup)

	common.SysLog(fmt.Sprintf("Total users: %d", totalUsers))
	common.SysLog(fmt.Sprintf("Users with valid group: %d", usersWithValidGroup))
	common.SysLog(fmt.Sprintf("Unmigrated users: %d", unmigrated))

	if unmigrated == 0 {
		common.SysLog("✅ Migration verification passed")
	} else {
		common.SysLog("⚠️  Migration verification completed with warnings")
	}

	return nil
}
