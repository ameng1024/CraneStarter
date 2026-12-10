package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"aurvis.cn/crane-starter/gin-template/internal/dto"
	"aurvis.cn/crane-starter/gin-template/internal/model"
	"aurvis.cn/crane-starter/gin-template/internal/repository"
)

var (
	ErrArticleNotFound  = errors.New("article not found")
	ErrCategoryNotFound = errors.New("article category not found")
	ErrCategoryExists   = errors.New("article category already exists")
	ErrCategoryInUse    = errors.New("article category is in use")
)

// ArticleService 文章管理服务接口
type ArticleService interface {
	ListArticles(ctx context.Context, req *dto.ListArticlesRequest) (*dto.ArticleListResponse, error)
	GetArticle(ctx context.Context, id string) (*dto.ArticleResponse, error)
	CreateArticle(ctx context.Context, userID string, req *dto.CreateArticleRequest) (*dto.ArticleResponse, error)
	UpdateArticle(ctx context.Context, id string, req *dto.UpdateArticleRequest) (*dto.ArticleResponse, error)
	DeleteArticle(ctx context.Context, id string) error

	ListCategories(ctx context.Context) ([]dto.CategoryResponse, error)
	CreateCategory(ctx context.Context, req *dto.CategoryRequest) (*dto.CategoryResponse, error)
	UpdateCategory(ctx context.Context, id string, req *dto.UpdateCategoryRequest) (*dto.CategoryResponse, error)
	DeleteCategory(ctx context.Context, id string) error
}

type articleService struct {
	articleRepo repository.ArticleRepository
	userRepo    repository.UserRepository
}

// NewArticleService 创建文章服务实例
func NewArticleService(
	articleRepo repository.ArticleRepository,
	userRepo repository.UserRepository,
) ArticleService {
	return &articleService{
		articleRepo: articleRepo,
		userRepo:    userRepo,
	}
}

func (s *articleService) ListArticles(ctx context.Context, req *dto.ListArticlesRequest) (*dto.ArticleListResponse, error) {
	req.SetDefaults()
	offset := (req.Page - 1) * req.PageSize
	filter := repository.ArticleFilter{
		Keyword:    strings.TrimSpace(req.Keyword),
		CategoryID: req.CategoryID,
		Status:     req.Status,
	}

	articles, err := s.articleRepo.ListArticles(ctx, filter, offset, req.PageSize)
	if err != nil {
		return nil, err
	}
	total, err := s.articleRepo.CountArticles(ctx, filter)
	if err != nil {
		return nil, err
	}
	published, err := s.articleRepo.CountArticlesByStatus(ctx, model.ArticleStatusPublished)
	if err != nil {
		return nil, err
	}
	draft, err := s.articleRepo.CountArticlesByStatus(ctx, model.ArticleStatusDraft)
	if err != nil {
		return nil, err
	}

	categoryNames, err := s.categoryNameMap(ctx)
	if err != nil {
		return nil, err
	}

	list := make([]*dto.ArticleResponse, len(articles))
	for i, article := range articles {
		list[i] = toArticleResponse(article, categoryNames[article.CategoryID])
	}

	return &dto.ArticleListResponse{
		Page:           req.Page,
		PageSize:       req.PageSize,
		Total:          total,
		PublishedCount: published,
		DraftCount:     draft,
		List:           list,
	}, nil
}

func (s *articleService) GetArticle(ctx context.Context, id string) (*dto.ArticleResponse, error) {
	article, err := s.articleRepo.GetArticle(ctx, id)
	if err != nil {
		return nil, err
	}
	if article == nil {
		return nil, ErrArticleNotFound
	}

	categoryName := ""
	category, err := s.articleRepo.GetCategory(ctx, article.CategoryID)
	if err != nil {
		return nil, err
	}
	if category != nil {
		categoryName = category.Name
	}

	return toArticleResponse(article, categoryName), nil
}

func (s *articleService) CreateArticle(ctx context.Context, userID string, req *dto.CreateArticleRequest) (*dto.ArticleResponse, error) {
	category, err := s.articleRepo.GetCategory(ctx, req.CategoryID)
	if err != nil {
		return nil, err
	}
	if category == nil {
		return nil, ErrCategoryNotFound
	}

	authorName := ""
	if user, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return nil, err
	} else if user != nil {
		authorName = user.Nickname
		if authorName == "" {
			authorName = user.Username
		}
	}

	status := req.Status
	if status == "" {
		status = model.ArticleStatusDraft
	}

	now := time.Now()
	article := &model.Article{
		ID:         uuid.New().String(),
		Title:      strings.TrimSpace(req.Title),
		CategoryID: req.CategoryID,
		Summary:    strings.TrimSpace(req.Summary),
		Content:    req.Content,
		Cover:      req.Cover,
		Status:     status,
		AuthorID:   userID,
		AuthorName: authorName,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if status == model.ArticleStatusPublished {
		article.PublishedAt = &now
	}

	if err := s.articleRepo.CreateArticle(ctx, article); err != nil {
		return nil, err
	}

	return toArticleResponse(article, category.Name), nil
}

func (s *articleService) UpdateArticle(ctx context.Context, id string, req *dto.UpdateArticleRequest) (*dto.ArticleResponse, error) {
	article, err := s.articleRepo.GetArticle(ctx, id)
	if err != nil {
		return nil, err
	}
	if article == nil {
		return nil, ErrArticleNotFound
	}

	categoryName := ""
	if req.CategoryID != nil && *req.CategoryID != article.CategoryID {
		category, err := s.articleRepo.GetCategory(ctx, *req.CategoryID)
		if err != nil {
			return nil, err
		}
		if category == nil {
			return nil, ErrCategoryNotFound
		}
		article.CategoryID = *req.CategoryID
		categoryName = category.Name
	}
	if req.Title != nil {
		article.Title = strings.TrimSpace(*req.Title)
	}
	if req.Summary != nil {
		article.Summary = strings.TrimSpace(*req.Summary)
	}
	if req.Content != nil {
		article.Content = *req.Content
	}
	if req.Cover != nil {
		article.Cover = *req.Cover
	}
	if req.Status != nil {
		article.Status = *req.Status
		if *req.Status == model.ArticleStatusPublished {
			if article.PublishedAt == nil {
				now := time.Now()
				article.PublishedAt = &now
			}
		} else {
			article.PublishedAt = nil
		}
	}

	if err := s.articleRepo.UpdateArticle(ctx, article); err != nil {
		return nil, err
	}

	if categoryName == "" {
		if category, err := s.articleRepo.GetCategory(ctx, article.CategoryID); err != nil {
			return nil, err
		} else if category != nil {
			categoryName = category.Name
		}
	}

	return toArticleResponse(article, categoryName), nil
}

func (s *articleService) DeleteArticle(ctx context.Context, id string) error {
	article, err := s.articleRepo.GetArticle(ctx, id)
	if err != nil {
		return err
	}
	if article == nil {
		return ErrArticleNotFound
	}
	return s.articleRepo.DeleteArticle(ctx, id)
}

func (s *articleService) ListCategories(ctx context.Context) ([]dto.CategoryResponse, error) {
	categories, err := s.articleRepo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	counts, err := s.articleRepo.CountByCategory(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]dto.CategoryResponse, len(categories))
	for i, category := range categories {
		items[i] = dto.CategoryResponse{
			ID:           category.ID,
			Name:         category.Name,
			Description:  category.Description,
			Sort:         category.Sort,
			ArticleCount: counts[category.ID],
			CreatedAt:    category.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}
	return items, nil
}

func (s *articleService) CreateCategory(ctx context.Context, req *dto.CategoryRequest) (*dto.CategoryResponse, error) {
	name := strings.TrimSpace(req.Name)
	existing, err := s.articleRepo.GetCategoryByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrCategoryExists
	}

	now := time.Now()
	category := &model.ArticleCategory{
		ID:          uuid.New().String(),
		Name:        name,
		Description: strings.TrimSpace(req.Description),
		Sort:        req.Sort,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.articleRepo.CreateCategory(ctx, category); err != nil {
		return nil, err
	}

	return &dto.CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		Sort:        category.Sort,
		CreatedAt:   category.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *articleService) UpdateCategory(ctx context.Context, id string, req *dto.UpdateCategoryRequest) (*dto.CategoryResponse, error) {
	category, err := s.articleRepo.GetCategory(ctx, id)
	if err != nil {
		return nil, err
	}
	if category == nil {
		return nil, ErrCategoryNotFound
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name != category.Name {
			existing, err := s.articleRepo.GetCategoryByName(ctx, name)
			if err != nil {
				return nil, err
			}
			if existing != nil && existing.ID != category.ID {
				return nil, ErrCategoryExists
			}
		}
		category.Name = name
	}
	if req.Description != nil {
		category.Description = strings.TrimSpace(*req.Description)
	}
	if req.Sort != nil {
		category.Sort = *req.Sort
	}

	if err := s.articleRepo.UpdateCategory(ctx, category); err != nil {
		return nil, err
	}

	counts, err := s.articleRepo.CountByCategory(ctx)
	if err != nil {
		return nil, err
	}

	return &dto.CategoryResponse{
		ID:           category.ID,
		Name:         category.Name,
		Description:  category.Description,
		Sort:         category.Sort,
		ArticleCount: counts[category.ID],
		CreatedAt:    category.CreatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *articleService) DeleteCategory(ctx context.Context, id string) error {
	category, err := s.articleRepo.GetCategory(ctx, id)
	if err != nil {
		return err
	}
	if category == nil {
		return ErrCategoryNotFound
	}

	counts, err := s.articleRepo.CountByCategory(ctx)
	if err != nil {
		return err
	}
	if counts[id] > 0 {
		return ErrCategoryInUse
	}

	return s.articleRepo.DeleteCategory(ctx, id)
}

func (s *articleService) categoryNameMap(ctx context.Context) (map[string]string, error) {
	categories, err := s.articleRepo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(categories))
	for _, category := range categories {
		names[category.ID] = category.Name
	}
	return names, nil
}

func toArticleResponse(article *model.Article, categoryName string) *dto.ArticleResponse {
	publishedAt := ""
	if article.PublishedAt != nil {
		publishedAt = article.PublishedAt.Format("2006-01-02 15:04:05")
	}
	return &dto.ArticleResponse{
		ID:           article.ID,
		Title:        article.Title,
		CategoryID:   article.CategoryID,
		CategoryName: categoryName,
		Summary:      article.Summary,
		Content:      article.Content,
		Cover:        article.Cover,
		Status:       article.Status,
		AuthorID:     article.AuthorID,
		AuthorName:   article.AuthorName,
		Views:        article.Views,
		PublishedAt:  publishedAt,
		CreatedAt:    article.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:    article.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}
