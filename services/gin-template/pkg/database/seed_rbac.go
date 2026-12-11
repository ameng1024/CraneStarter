package database

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

type seedRole struct {
	Code        string
	Name        string
	Description string
	Permissions []string
}

// seedRoles 内置角色。只在角色不存在时插入，不覆盖后台里改过的权限。
var seedRoles = []seedRole{
	{
		Code:        model.RoleSystem,
		Name:        "超级管理员",
		Description: "内置角色，固定拥有全部权限，不可编辑或删除",
		Permissions: []string{"*"},
	},
	{
		Code:        "operator",
		Name:        "运营",
		Description: "可维护内容、会员、消息与素材，不能改系统配置和角色权限",
		Permissions: []string{
			"dashboard.read",
			"system.users.read",
			"system.dict.read",
			"system.media.read", "system.media.write",
			"system.settings.read",
			"content.read", "content.write",
			"membership.read",
			"presence.read",
			"messages.read", "messages.write",
			"refund.read", "refund.write",
			"reconcile.read", "reconcile.write",
			"points.read", "points.write",
		},
	},
	{
		Code:        "viewer",
		Name:        "只读",
		Description: "只能查看，适合临时排障或外部审计",
		Permissions: []string{
			"dashboard.read",
			"system.users.read",
			"system.dict.read",
			"system.media.read",
			"system.settings.read",
			"content.read",
			"membership.read",
			"presence.read",
			"messages.read",
			"refund.read",
			"reconcile.read",
			"points.read",
		},
	},
}

// SeedRBACRoles 初始化内置角色与权限点
func SeedRBACRoles(db *gorm.DB) error {
	for _, item := range seedRoles {
		var existing model.Role
		err := db.Where("code = ?", item.Code).First(&existing).Error
		switch {
		case err == nil:
			continue
		case errors.Is(err, gorm.ErrRecordNotFound):
		default:
			return err
		}

		role := &model.Role{
			ID:          uuid.NewString(),
			Code:        item.Code,
			Name:        item.Name,
			Description: item.Description,
			IsSystem:    item.Code == model.RoleSystem,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		if err := db.Create(role).Error; err != nil {
			if isDuplicateKey(err) {
				continue
			}
			return err
		}
		if len(item.Permissions) == 0 {
			continue
		}
		rows := make([]model.RolePermission, 0, len(item.Permissions))
		for _, permission := range item.Permissions {
			rows = append(rows, model.RolePermission{RoleCode: role.Code, Permission: permission})
		}
		if err := db.Create(&rows).Error; err != nil {
			return err
		}
	}
	return nil
}

type seedDict struct {
	Code  string
	Name  string
	Items []model.DictItem
}

// SeedDictionaries 初始化两个通用字典，给后续枚举管理一个参照
func SeedDictionaries(db *gorm.DB) error {
	dicts := []seedDict{
		{
			Code: "feedback_type",
			Name: "反馈类型",
			Items: []model.DictItem{
				{Label: "功能建议", Value: model.FeedbackKindSuggestion, Sort: 1},
				{Label: "内容纠错", Value: model.FeedbackKindContent, Sort: 2},
				{Label: "产品体验", Value: model.FeedbackKindExperience, Sort: 3},
				{Label: "账号问题", Value: model.FeedbackKindAccount, Sort: 4},
				{Label: "其他", Value: model.FeedbackKindOther, Sort: 5},
			},
		},
		{
			Code: "order_status",
			Name: "订单状态",
			Items: []model.DictItem{
				{Label: "待支付", Value: model.OrderStatusPending, Sort: 1, Color: "gold"},
				{Label: "已支付", Value: model.OrderStatusPaid, Sort: 2, Color: "green"},
				{Label: "已退款", Value: model.OrderStatusRefunded, Sort: 3, Color: "red"},
				{Label: "已取消", Value: model.OrderStatusCanceled, Sort: 4, Color: "default"},
				{Label: "已过期", Value: model.OrderStatusExpired, Sort: 5, Color: "default"},
			},
		},
	}

	for _, item := range dicts {
		var existing model.DictType
		err := db.Where("code = ?", item.Code).First(&existing).Error
		switch {
		case err == nil:
			continue
		case errors.Is(err, gorm.ErrRecordNotFound):
		default:
			return err
		}

		dictType := &model.DictType{
			ID:        uuid.NewString(),
			Code:      item.Code,
			Name:      item.Name,
			IsSystem:  true,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := db.Create(dictType).Error; err != nil {
			if isDuplicateKey(err) {
				continue
			}
			return err
		}
		rows := make([]model.DictItem, 0, len(item.Items))
		for _, entry := range item.Items {
			entry.ID = uuid.NewString()
			entry.DictCode = item.Code
			entry.Status = model.DictStatusEnabled
			entry.CreatedAt = time.Now()
			entry.UpdatedAt = time.Now()
			rows = append(rows, entry)
		}
		if err := db.Create(&rows).Error; err != nil {
			return err
		}
	}
	return nil
}
