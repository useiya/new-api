package model

import (
	"errors"
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// UserGroup 用户分组表
type UserGroup struct {
	ID        int     `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string  `json:"name" gorm:"type:varchar(64);uniqueIndex;not null"`
	Ratio     float64 `json:"ratio" gorm:"type:decimal(10,4);default:1.0;not null"`
	Status    int     `json:"status" gorm:"type:int;default:1;not null"` // 1=enabled, 0=disabled
	Remark    string  `json:"remark" gorm:"type:varchar(255)"`
	CreatedAt int64   `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt int64   `json:"updated_at" gorm:"autoUpdateTime"`
}

func (UserGroup) TableName() string {
	return "user_groups"
}

// GetAllUserGroups 获取所有分组
func GetAllUserGroups() ([]*UserGroup, error) {
	var groups []*UserGroup
	err := DB.Order("id ASC").Find(&groups).Error
	return groups, err
}

// GetUserGroupByID 根据 ID 获取分组
func GetUserGroupByID(id int) (*UserGroup, error) {
	var group UserGroup
	err := DB.Where("id = ?", id).First(&group).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("分组不存在")
		}
		return nil, err
	}
	return &group, nil
}

// GetUserGroupByName 根据名称获取分组
func GetUserGroupByName(name string) (*UserGroup, error) {
	var group UserGroup
	err := DB.Where("name = ?", name).First(&group).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("分组不存在")
		}
		return nil, err
	}
	return &group, nil
}

func NormalizeUserGroupName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "default"
	}
	return name
}

func GetOrCreateUserGroupByNameTx(tx *gorm.DB, name string) (*UserGroup, error) {
	name = NormalizeUserGroupName(name)
	if tx == nil {
		tx = DB
	}
	var group UserGroup
	err := tx.Where("name = ?", name).First(&group).Error
	if err == nil {
		return &group, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	group = UserGroup{
		Name:   name,
		Ratio:  1.0,
		Status: 1,
		Remark: fmt.Sprintf("自动创建自用户分组: %s", name),
	}
	if err := tx.Create(&group).Error; err != nil {
		return nil, err
	}
	return &group, nil
}

func SetUserGroupByNameTx(tx *gorm.DB, userId int, groupName string) (string, error) {
	if userId <= 0 {
		return "", errors.New("invalid userId")
	}
	if tx == nil {
		tx = DB
	}
	group, err := GetOrCreateUserGroupByNameTx(tx, groupName)
	if err != nil {
		return "", err
	}
	updates := map[string]interface{}{
		"group_id": group.ID,
		"group":    group.Name,
	}
	if err := tx.Model(&User{}).Where("id = ?", userId).Updates(updates).Error; err != nil {
		return "", err
	}
	return group.Name, nil
}

// CreateUserGroup 创建分组
func CreateUserGroup(group *UserGroup) error {
	group.Name = NormalizeUserGroupName(group.Name)
	// 检查名称是否已存在
	var count int64
	err := DB.Model(&UserGroup{}).Where("name = ?", group.Name).Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("分组名称已存在")
	}

	// 创建
	return DB.Create(group).Error
}

// UpdateUserGroup 更新分组
func UpdateUserGroup(group *UserGroup) error {
	group.Name = NormalizeUserGroupName(group.Name)
	// 检查是否存在
	var exists UserGroup
	err := DB.Where("id = ?", group.ID).First(&exists).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("分组不存在")
		}
		return err
	}

	// 检查名称是否与其他分组冲突
	var count int64
	err = DB.Model(&UserGroup{}).
		Where("name = ? AND id != ?", group.Name, group.ID).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("分组名称已存在")
	}

	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&UserGroup{}).
			Where("id = ?", group.ID).
			Updates(map[string]interface{}{
				"name":   group.Name,
				"ratio":  group.Ratio,
				"status": group.Status,
				"remark": group.Remark,
			}).Error; err != nil {
			return err
		}
		if exists.Name != group.Name {
			return tx.Model(&User{}).Where("group_id = ?", group.ID).Update("group", group.Name).Error
		}
		return nil
	})
}

// DeleteUserGroup 删除分组
func DeleteUserGroup(id int) error {
	// 检查是否有用户使用该分组
	var count int64
	err := DB.Model(&User{}).Where("group_id = ?", id).Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("该分组正被 %d 个用户使用，无法删除", count)
	}

	// 删除
	result := DB.Where("id = ?", id).Delete(&UserGroup{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("分组不存在")
	}

	return nil
}

// GetUserCountByGroupID 获取分组的用户数量
func GetUserCountByGroupID(groupID int) (int64, error) {
	var count int64
	err := DB.Model(&User{}).Where("group_id = ?", groupID).Count(&count).Error
	return count, err
}

// InitDefaultUserGroups 初始化默认分组
func InitDefaultUserGroups() error {
	// 检查是否已经初始化
	var count int64
	err := DB.Model(&UserGroup{}).Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		common.SysLog("User groups already initialized, skipping")
		return nil
	}

	// 创建默认分组
	defaultGroups := []*UserGroup{
		{
			Name:   "default",
			Ratio:  1.0,
			Status: 1,
			Remark: "默认分组",
		},
		{
			Name:   "vip",
			Ratio:  1.0,
			Status: 1,
			Remark: "VIP 分组",
		},
		{
			Name:   "svip",
			Ratio:  1.0,
			Status: 1,
			Remark: "SVIP 分组",
		},
	}

	for _, group := range defaultGroups {
		err = DB.Create(group).Error
		if err != nil {
			return err
		}
	}

	common.SysLog("Default user groups initialized")
	return nil
}
