package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"aurvis.cn/crane-starter/gin-template/internal/model"
)

// ArticleFilter 文章列表筛选条件
type ArticleFilter struct {
	Keyword    string
	CategoryID string
	Status     string
}

// ArticleRepository 文章与分类仓储接口
type ArticleRepository interface {
	ListArticles(ctx context.Context, filter ArticleFilter, offset, limit int) ([]*model.Article, error)
	CountArticles(ctx context.Context, filter ArticleFilter) (int64, error)
	CountArticlesByStatus(ctx context.Context, status string) (int64, error)
	GetArticle(ctx context.Context, id string) (*model.Article, error)
	CreateArticle(ctx context.Context, article *model.Article) error
	UpdateArticle(ctx context.Context, article *model.Article) error
	DeleteArticle(ctx context.Context, id string) error

	ListCategories(ctx context.Context) ([]*model.ArticleCategory, error)
	GetCategory(ctx context.Context, id string) (*model.ArticleCategory, error)
	GetCategoryByName(ctx context.Context, name string) (*model.ArticleCategory, error)
	CreateCategory(ctx context.Context, category *model.ArticleCategory) error
	UpdateCategory(ctx context.Context, category *model.ArticleCategory) error
	DeleteCategory(ctx context.Context, id string) error
	CountByCategory(ctx context.Context) (map[string]int64, error)
}

type articleRepository struct {
	db *gorm.DB
}

// NewArticleRepository 创建文章仓储实例
func NewArticleRepository(db *gorm.DB) ArticleRepository {
	return &articleRepository{db: db}
}

func (r *articleRepository) articleQuery(ctx context.Context, filter ArticleFilter) *gorm.DB {
	query := r.db.WithContext(ctx).Model(&model.Article{})
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("title ILIKE ? OR summary ILIKE ?", like, like)
	}
	if filter.CategoryID != "" {
		query = query.Where("category_id = ?", filter.CategoryID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	return query
}

func (r *articleRepository) ListArticles(ctx context.Context, filter ArticleFilter, offset, limit int) ([]*model.Article, error) {
	var articles []*model.Article
	err := r.articleQuery(ctx, filter).
		Order("updated_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&articles).Error
	return articles, err
}

func (r *articleRepository) CountArticles(ctx context.Context, filter ArticleFilter) (int64, error) {
	var count int64
	err := r.articleQuery(ctx, filter).Count(&count).Error
	return count, err
}

func (r *articleRepository) CountArticlesByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Article{}).Where("status = ?", status).Count(&count).Error
	return count, err
}

func (r *articleRepository) GetArticle(ctx context.Context, id string) (*model.Article, error) {
	var article model.Article
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&article).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &article, nil
}

func (r *articleRepository) CreateArticle(ctx context.Context, article *model.Article) error {
	return r.db.WithContext(ctx).Create(article).Error
}

func (r *articleRepository) UpdateArticle(ctx context.Context, article *model.Article) error {
	return r.db.WithContext(ctx).Save(article).Error
}

func (r *articleRepository) DeleteArticle(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.Article{}, "id = ?", id).Error
}

func (r *articleRepository) ListCategories(ctx context.Context) ([]*model.ArticleCategory, error) {
	var categories []*model.ArticleCategory
	err := r.db.WithContext(ctx).
		Order("sort ASC").
		Order("created_at ASC").
		Find(&categories).Error
	return categories, err
}

func (r *articleRepository) GetCategory(ctx context.Context, id string) (*model.ArticleCategory, error) {
	var category model.ArticleCategory
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&category).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}

func (r *articleRepository) GetCategoryByName(ctx context.Context, name string) (*model.ArticleCategory, error) {
	var category model.ArticleCategory
	err := r.db.WithContext(ctx).Where("name = ?", name).First(&category).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}

func (r *articleRepository) CreateCategory(ctx context.Context, category *model.ArticleCategory) error {
	return r.db.WithContext(ctx).Create(category).Error
}

func (r *articleRepository) UpdateCategory(ctx context.Context, category *model.ArticleCategory) error {
	return r.db.WithContext(ctx).Save(category).Error
}

func (r *articleRepository) DeleteCategory(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.ArticleCategory{}, "id = ?", id).Error
}

func (r *articleRepository) CountByCategory(ctx context.Context) (map[string]int64, error) {
	var rows []struct {
		CategoryID string
		Count      int64
	}
	if err := r.db.WithContext(ctx).
		Model(&model.Article{}).
		Select("category_id, count(*) as count").
		Group("category_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	counts := make(map[string]int64, len(rows))
	for _, row := range rows {
		counts[row.CategoryID] = row.Count
	}
	return counts, nil
}
