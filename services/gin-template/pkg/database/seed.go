package database

import (
	"errors"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// isDuplicateKey 判断是否为唯一键冲突，用于「并发/历史脏数据」时把插入当作已完成
func isDuplicateKey(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "unique constraint")
}

// ensureSeedUser 幂等地补齐一个内置账号：
// 已存在（包括被软删除的）就恢复成可用状态，不存在才插入。
// 老实现只按 username 计数，账号被软删过就会撞主键，直接把服务启崩。
func ensureSeedUser(db *gorm.DB, user *model.User) error {
	var existing model.User
	err := db.Unscoped().
		Where("id = ? OR username = ?", user.ID, user.Username).
		First(&existing).Error
	switch {
	case err == nil:
		return db.Unscoped().Model(&model.User{}).
			Where("id = ?", existing.ID).
			Updates(map[string]any{"deleted_at": nil, "disabled": false}).Error
	case errors.Is(err, gorm.ErrRecordNotFound):
		if createErr := db.Create(user).Error; createErr != nil {
			if isDuplicateKey(createErr) {
				return nil
			}
			return createErr
		}
		return nil
	default:
		return err
	}
}

// 首次启动创建 admin 时使用；不设置则保留模板默认口令。
func initialAdminPassword() string {
	if password := os.Getenv("SEED_ADMIN_PASSWORD"); password != "" {
		return password
	}
	return "ant.design" // pragma: allowlist secret
}

// SeedDefaultAccount 首次启动时准备一个可登录的默认账号，
// 让管理端个人中心 / 个人设置页能直接联调。已存在则不处理。
func SeedDefaultAccount(db *gorm.DB) error {
	var adminCount int64
	if err := db.Unscoped().Model(&model.User{}).Where("username = ?", "admin").Count(&adminCount).Error; err != nil {
		return err
	}
	if adminCount > 0 {
		// 账号已存在（可能被软删）：恢复可用，保留原密码
		if err := db.Unscoped().Model(&model.User{}).
			Where("username = ?", "admin").
			Updates(map[string]any{"deleted_at": nil, "disabled": false, "role": model.RoleSystem}).Error; err != nil {
			return err
		}
		return ensureAdminNotificationSettings(db, "admin")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(initialAdminPassword()), 14) // pragma: allowlist secret
	if err != nil {
		return err
	}

	admin := &model.User{
		ID:               "00000000-0000-0000-0000-000000000001",
		Username:         "admin",
		Email:            "admin@cranestarter.dev",
		Password:         string(hashed),
		Role:             model.RoleSystem,
		Nickname:         "管理员",
		Signature:        "CraneStarter 原生多端模板维护者",
		Title:            "全栈开发",
		Team:             "CraneStarter",
		Province:         "浙江省",
		City:             "杭州市",
		Address:          "西湖区三墩镇",
		Tags:             "全栈,Go,Gin,React",
		PasswordStrength: "strong",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if err := ensureSeedUser(db, admin); err != nil {
		return err
	}

	return ensureAdminNotificationSettings(db, admin.Username)
}

// ensureAdminNotificationSettings 补齐默认通知开关，已存在则跳过
func ensureAdminNotificationSettings(db *gorm.DB, username string) error {
	var admin model.User
	if err := db.Unscoped().Where("username = ?", username).First(&admin).Error; err != nil {
		return err
	}
	for _, key := range []string{"user-message", "system-message", "todo-task"} {
		var count int64
		if err := db.Model(&model.UserNotificationSetting{}).
			Where("user_id = ? AND key = ?", admin.ID, key).
			Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		if err := db.Create(&model.UserNotificationSetting{
			UserID:  admin.ID,
			Key:     key,
			Enabled: true,
		}).Error; err != nil && !isDuplicateKey(err) {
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
	if err := db.Unscoped().Model(&model.User{}).Where("username = ? OR id = ?", "demo", "00000000-0000-0000-0000-000000000002").Count(&demoCount).Error; err != nil {
		return err
	}
	if demoCount == 0 {
		hashed, err := bcrypt.GenerateFromPassword([]byte("demo123456"), 14) // pragma: allowlist secret
		if err != nil {
			return err
		}
		demo := &model.User{
			ID:        "00000000-0000-0000-0000-000000000002",
			Username:  "demo",
			Email:     "demo@cranestarter.dev",
			Password:  string(hashed),
			Role:      model.RoleUser,
			Nickname:  "普通用户",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := ensureSeedUser(db, demo); err != nil {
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
		if err := db.Unscoped().Model(&model.ArticleCategory{}).Where("name = ?", item.Name).Count(&count).Error; err != nil {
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
	// users.phone 是手机号登录的查询入口，和绑定关系保持一致；只在为空时补。
	if err := db.Model(&model.User{}).
		Where("id = ? AND (phone = '' OR phone IS NULL)", userID).
		Update("phone", phone).Error; err != nil {
		return err
	}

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

// SeedAppVersionPolicies 初始化 iOS / Android 版本策略，默认关闭强制更新。
func SeedAppVersionPolicies(db *gorm.DB) error {
	for _, platform := range []string{model.AppPlatformIOS, model.AppPlatformAndroid, model.AppPlatformHarmony} {
		var count int64
		if err := db.Model(&model.AppVersionPolicy{}).Where("platform = ?", platform).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			continue
		}
		now := time.Now()
		if err := db.Create(&model.AppVersionPolicy{
			ID:            uuid.New().String(),
			Platform:      platform,
			MinVersion:    "1.0.0",
			LatestVersion: "1.0.0",
			Enabled:       false,
			CreatedAt:     now,
			UpdatedAt:     now,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

// SeedFeedbacks 首次启动时准备几条演示反馈，方便反馈工单页直接联调。
func SeedFeedbacks(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.Feedback{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	adminID := "00000000-0000-0000-0000-000000000001"
	demoID := "00000000-0000-0000-0000-000000000002"
	now := time.Now()
	handledAt := now.Add(-time.Hour)
	items := []*model.Feedback{
		{
			ID:        uuid.NewString(),
			UserID:    &demoID,
			Kind:      model.FeedbackKindExperience,
			Content:   "文章编辑器的工具栏在小屏笔记本上会换行，切换段落后要重新滚动，能不能把常用按钮收进一个更多菜单里？",
			Source:    model.FeedbackSourceWeb,
			Status:    model.FeedbackStatusPending,
			CreatedAt: now.Add(-35 * time.Minute),
			UpdatedAt: now.Add(-35 * time.Minute),
		},
		{
			ID:        uuid.NewString(),
			UserID:    &adminID,
			Kind:      model.FeedbackKindSuggestion,
			Content:   "希望站点管理的 Banner 支持按时间段自动上下线，活动结束后不用人工记得去关。",
			Source:    model.FeedbackSourceIOS,
			Status:    model.FeedbackStatusPending,
			CreatedAt: now.Add(-3 * time.Hour),
			UpdatedAt: now.Add(-3 * time.Hour),
		},
		{
			ID:        uuid.NewString(),
			Kind:      model.FeedbackKindContent,
			Content:   "文章《CraneStarter 多端发布说明》里写的版本号还是 1.1.0，实际最新版已经是 1.3.0 了，麻烦更新一下。",
			Contact:   "reader@example.com",
			Source:    model.FeedbackSourceAndroid,
			Status:    model.FeedbackStatusPending,
			CreatedAt: now.Add(-7 * time.Hour),
			UpdatedAt: now.Add(-7 * time.Hour),
		},
		{
			ID:        uuid.NewString(),
			UserID:    &demoID,
			Kind:      model.FeedbackKindAccount,
			Content:   "换手机号以后旧号码还能收到登录验证码，新号码反而提示未绑定，账号绑定这块需要检查一下。",
			Contact:   "13900139000",
			Source:    model.FeedbackSourceHarmonyOS,
			Status:    model.FeedbackStatusPending,
			CreatedAt: now.Add(-26 * time.Hour),
			UpdatedAt: now.Add(-26 * time.Hour),
		},
		{
			ID:        uuid.NewString(),
			UserID:    &adminID,
			Kind:      model.FeedbackKindSuggestion,
			Content:   "后台右上角可以加一个快速切换站点或环境的入口，测试和正式来回切太麻烦。",
			Source:    model.FeedbackSourceWeb,
			Status:    model.FeedbackStatusDone,
			AdminNote: "已记录到管理端体验优化清单，后续版本统一处理。",
			HandledBy: "admin",
			HandledAt: &handledAt,
			CreatedAt: now.Add(-30 * time.Hour),
			UpdatedAt: handledAt,
		},
		{
			ID:        uuid.NewString(),
			Kind:      model.FeedbackKindOther,
			Content:   "App 启动页在弱网下会停留很久，希望能加一个跳过按钮，不要一直卡在 logo 页。",
			Contact:   "wx: cranestarter_feedback",
			Source:    model.FeedbackSourceMiniApp,
			Status:    model.FeedbackStatusDone,
			AdminNote: "已在 1.3.0 增加启动页超时跳过逻辑。",
			HandledBy: "admin",
			HandledAt: &handledAt,
			CreatedAt: now.Add(-48 * time.Hour),
			UpdatedAt: handledAt,
		},
	}
	return db.Create(&items).Error
}
