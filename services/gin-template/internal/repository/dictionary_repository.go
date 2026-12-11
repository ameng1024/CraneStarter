package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// DictionaryRepository 数据字典仓储
type DictionaryRepository interface {
	ListTypes(ctx context.Context, keyword string) ([]*model.DictType, error)
	GetTypeByID(ctx context.Context, id string) (*model.DictType, error)
	GetTypeByCode(ctx context.Context, code string) (*model.DictType, error)
	CreateType(ctx context.Context, dictType *model.DictType) error
	UpdateType(ctx context.Context, dictType *model.DictType) error
	DeleteType(ctx context.Context, id string) error
	CountItems(ctx context.Context) (map[string]int64, error)

	ListItems(ctx context.Context, dictCode, keyword, status string) ([]*model.DictItem, error)
	GetItem(ctx context.Context, id string) (*model.DictItem, error)
	CreateItem(ctx context.Context, item *model.DictItem) error
	UpdateItem(ctx context.Context, item *model.DictItem) error
	DeleteItem(ctx context.Context, id string) error
	FindItemByValue(ctx context.Context, dictCode, value string, excludeID string) (*model.DictItem, error)
}

type dictionaryRepository struct {
	db *gorm.DB
}

// NewDictionaryRepository 创建数据字典仓储实例
func NewDictionaryRepository(db *gorm.DB) DictionaryRepository {
	return &dictionaryRepository{db: db}
}

func (r *dictionaryRepository) ListTypes(ctx context.Context, keyword string) ([]*model.DictType, error) {
	var types []*model.DictType
	query := r.db.WithContext(ctx).Model(&model.DictType{})
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("code ILIKE ? OR name ILIKE ?", like, like)
	}
	err := query.Order("is_system DESC").Order("code ASC").Find(&types).Error
	return types, err
}

func (r *dictionaryRepository) GetTypeByID(ctx context.Context, id string) (*model.DictType, error) {
	var dictType model.DictType
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&dictType).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &dictType, nil
}

func (r *dictionaryRepository) GetTypeByCode(ctx context.Context, code string) (*model.DictType, error) {
	var dictType model.DictType
	if err := r.db.WithContext(ctx).Where("code = ?", code).First(&dictType).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &dictType, nil
}

func (r *dictionaryRepository) CreateType(ctx context.Context, dictType *model.DictType) error {
	return r.db.WithContext(ctx).Create(dictType).Error
}

func (r *dictionaryRepository) UpdateType(ctx context.Context, dictType *model.DictType) error {
	return r.db.WithContext(ctx).Model(dictType).
		Select("name", "remark", "updated_at").
		Updates(dictType).Error
}

func (r *dictionaryRepository) DeleteType(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var dictType model.DictType
		if err := tx.Where("id = ?", id).First(&dictType).Error; err != nil {
			return err
		}
		if err := tx.Where("dict_code = ?", dictType.Code).Delete(&model.DictItem{}).Error; err != nil {
			return err
		}
		return tx.Delete(&model.DictType{}, "id = ?", id).Error
	})
}

func (r *dictionaryRepository) CountItems(ctx context.Context) (map[string]int64, error) {
	type row struct {
		DictCode string
		Count    int64
	}
	var rows []row
	if err := r.db.WithContext(ctx).Model(&model.DictItem{}).
		Select("dict_code, count(*) as count").
		Group("dict_code").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	counts := make(map[string]int64, len(rows))
	for _, item := range rows {
		counts[item.DictCode] = item.Count
	}
	return counts, nil
}

func (r *dictionaryRepository) ListItems(ctx context.Context, dictCode, keyword, status string) ([]*model.DictItem, error) {
	var items []*model.DictItem
	query := r.db.WithContext(ctx).Model(&model.DictItem{}).Where("dict_code = ?", dictCode)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("label ILIKE ? OR value ILIKE ?", like, like)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	err := query.Order("sort ASC").Order("created_at ASC").Limit(500).Find(&items).Error
	return items, err
}

func (r *dictionaryRepository) GetItem(ctx context.Context, id string) (*model.DictItem, error) {
	var item model.DictItem
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&item).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (r *dictionaryRepository) CreateItem(ctx context.Context, item *model.DictItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *dictionaryRepository) UpdateItem(ctx context.Context, item *model.DictItem) error {
	return r.db.WithContext(ctx).Model(item).
		Select("label", "value", "sort", "status", "color", "remark", "updated_at").
		Updates(item).Error
}

func (r *dictionaryRepository) DeleteItem(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.DictItem{}, "id = ?", id).Error
}

func (r *dictionaryRepository) FindItemByValue(ctx context.Context, dictCode, value, excludeID string) (*model.DictItem, error) {
	var item model.DictItem
	query := r.db.WithContext(ctx).Where("dict_code = ? AND value = ?", dictCode, value)
	if excludeID != "" {
		query = query.Where("id <> ?", excludeID)
	}
	if err := query.First(&item).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}
