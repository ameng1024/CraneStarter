package database

import (
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/d60-Lab/gin-template/internal/model"
)

// SeedDefaultAccount 首次启动时准备一个可登录的默认账号，
// 让管理端个人中心 / 个人设置页能直接联调。已存在则不处理。
func SeedDefaultAccount(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.User{}).Where("username = ?", "admin").Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte("ant.design"), 14) // pragma: allowlist secret
	if err != nil {
		return err
	}

	admin := &model.User{
		ID:               "00000000-0000-0000-0000-000000000001",
		Username:         "admin",
		Email:            "admin@cranekit.dev",
		Password:         string(hashed),
		Role:             model.RoleSystem,
		Nickname:         "管理员",
		Signature:        "CraneKit 原生多端模板维护者",
		Title:            "全栈开发",
		Team:             "CraneKit",
		Province:         "浙江省",
		City:             "杭州市",
		Address:          "西湖区三墩镇",
		Tags:             "全栈,Go,Gin,React",
		PasswordStrength: "strong",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if err := db.Create(admin).Error; err != nil {
		return err
	}

	for _, key := range []string{"user-message", "system-message", "todo-task"} {
		if err := db.Create(&model.UserNotificationSetting{
			UserID:  admin.ID,
			Key:     key,
			Enabled: true,
		}).Error; err != nil {
			return err
		}
	}

	return nil
}

// EnsureSystemAccounts 补齐账号体系：
//  1. admin 固定为系统账号（历史库升级后角色不会丢）；
//  2. admin 绑定演示手机号，手机号验证码登录可直接用；
//  3. 建一个普通用户 demo，用来验证“后台只能由系统账号登录”。
func EnsureSystemAccounts(db *gorm.DB) error {
	if err := db.Model(&model.User{}).
		Where("username = ?", "admin").
		Update("role", model.RoleSystem).Error; err != nil {
		return err
	}

	var admin model.User
	if err := db.Where("username = ?", "admin").First(&admin).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}

	if err := ensurePhoneBinding(db, admin.ID, "00000000-0000-0000-0000-000000000101", "13800138000"); err != nil {
		return err
	}

	var demoCount int64
	if err := db.Model(&model.User{}).Where("username = ?", "demo").Count(&demoCount).Error; err != nil {
		return err
	}
	if demoCount == 0 {
		hashed, err := bcrypt.GenerateFromPassword([]byte("demo123456"), 14) // pragma: allowlist secret
		if err != nil {
			return err
		}
		demo := &model.User{
			ID:       "00000000-0000-0000-0000-000000000002",
			Username: "demo",
			Email:    "demo@cranekit.dev",
			Password: string(hashed),
			Role:     model.RoleUser,
			Nickname: "普通用户",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := db.Create(demo).Error; err != nil {
			return err
		}
		if err := ensurePhoneBinding(db, demo.ID, "00000000-0000-0000-0000-000000000102", "13900139000"); err != nil {
			return err
		}
	}

	return nil
}

// SeedArticleCategories 首次启动时准备几个常用文章分类，已存在则跳过。
func SeedArticleCategories(db *gorm.DB) error {
	defaults := []struct {
		Name        string
		Description string
		Sort        int
	}{
		{Name: "产品动态", Description: "版本发布、功能更新与产品公告", Sort: 10},
		{Name: "技术分享", Description: "工程实践、架构设计与开发经验", Sort: 20},
		{Name: "使用教程", Description: "产品使用指南与最佳实践", Sort: 30},
	}

	for _, item := range defaults {
		var count int64
		if err := db.Model(&model.ArticleCategory{}).Where("name = ?", item.Name).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		now := time.Now()
		if err := db.Create(&model.ArticleCategory{
			ID:          uuid.New().String(),
			Name:        item.Name,
			Description: item.Description,
			Sort:        item.Sort,
			CreatedAt:   now,
			UpdatedAt:   now,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

// ensurePhoneBinding 用户还没有手机号绑定时，写入种子手机号；已有则保留用户自己的绑定。
func ensurePhoneBinding(db *gorm.DB, userID, id, phone string) error {
	var count int64
	if err := db.Model(&model.UserBinding{}).
		Where("user_id = ? AND provider = ?", userID, model.BindingProviderPhone).
		Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	return db.Create(&model.UserBinding{
		ID:       id,
		UserID:   userID,
		Provider: model.BindingProviderPhone,
		OpenID:   phone,
		Account:  phone,
		Nickname: phone,
		BoundAt:  time.Now(),
	}).Error
}
