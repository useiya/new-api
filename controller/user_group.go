package controller

import (
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

// GetAllUserGroups 获取所有分组
func GetAllUserGroups(c *gin.Context) {
	groups, err := model.GetAllUserGroups()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 获取每个分组的用户数量
	type GroupWithCount struct {
		*model.UserGroup
		UserCount int64 `json:"user_count"`
	}

	groupsWithCount := make([]GroupWithCount, 0, len(groups))
	for _, group := range groups {
		count, _ := model.GetUserCountByGroupID(group.ID)
		groupsWithCount = append(groupsWithCount, GroupWithCount{
			UserGroup: group,
			UserCount: count,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    groupsWithCount,
	})
}

// GetUserGroup 获取单个分组
func GetUserGroup(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的分组 ID",
		})
		return
	}

	group, err := model.GetUserGroupByID(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 获取用户数量
	userCount, _ := model.GetUserCountByGroupID(group.ID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"group":      group,
			"user_count": userCount,
		},
	})
}

// CreateUserGroup 创建分组
func CreateUserGroup(c *gin.Context) {
	var group model.UserGroup
	err := c.ShouldBindJSON(&group)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的参数",
		})
		return
	}

	// 验证必填字段
	if group.Name == "" {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "分组名称不能为空",
		})
		return
	}

	// 验证倍率范围
	if group.Ratio < 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "倍率不能小于 0",
		})
		return
	}

	// 默认值
	if group.Ratio == 0 {
		group.Ratio = 1.0
	}
	if group.Status == 0 {
		group.Status = 1
	}

	err = model.CreateUserGroup(&group)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 审计日志
	recordManageAudit(c, "user_group.create", map[string]interface{}{
		"group_id":   group.ID,
		"group_name": group.Name,
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    group,
	})
}

// UpdateUserGroup 更新分组
func UpdateUserGroup(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的分组 ID",
		})
		return
	}

	var group model.UserGroup
	err = c.ShouldBindJSON(&group)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的参数",
		})
		return
	}

	group.ID = id

	// 验证必填字段
	if group.Name == "" {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "分组名称不能为空",
		})
		return
	}

	// 验证倍率范围
	if group.Ratio < 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "倍率不能小于 0",
		})
		return
	}

	err = model.UpdateUserGroup(&group)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 审计日志
	recordManageAudit(c, "user_group.update", map[string]interface{}{
		"group_id":   group.ID,
		"group_name": group.Name,
	})

	// 清理所有使用该分组的用户缓存
	go clearGroupUsersCache(group.ID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    group,
	})
}

// DeleteUserGroup 删除分组
func DeleteUserGroup(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的分组 ID",
		})
		return
	}

	// 获取分组信息（用于审计日志）
	group, err := model.GetUserGroupByID(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	err = model.DeleteUserGroup(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 审计日志
	recordManageAudit(c, "user_group.delete", map[string]interface{}{
		"group_id":   id,
		"group_name": group.Name,
	})

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

// clearGroupUsersCache 清理分组下所有用户的缓存
func clearGroupUsersCache(groupID int) {
	if !common.RedisEnabled {
		return
	}

	// 查询使用该分组的所有用户
	var users []model.User
	err := model.DB.Select("id").Where("group_id = ?", groupID).Find(&users).Error
	if err != nil {
		common.SysLog("Failed to query users for cache clearing: " + err.Error())
		return
	}

	// 清理每个用户的缓存
	for _, user := range users {
		err = model.InvalidateUserCache(user.Id)
		if err != nil {
			common.SysLog("Failed to clear user cache: " + err.Error())
		}
	}

	common.SysLog("Cleared cache for " + strconv.Itoa(len(users)) + " users in group " + strconv.Itoa(groupID))
}
