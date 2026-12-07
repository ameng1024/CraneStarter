package dto

// CreateArticleRequest 新建文章
type CreateArticleRequest struct {
	Title      string `json:"title" binding:"required,min=1,max=200"`
	CategoryID string `json:"category_id" binding:"required"`
	Summary    string `json:"summary" binding:"omitempty,max=500"`
	Content    string `json:"content" binding:"omitempty"`
	Cover      string `json:"cover" binding:"omitempty,max=500"`
	Status     string `json:"status" binding:"omitempty,oneof=draft published"`
}

// UpdateArticleRequest 更新文章
type UpdateArticleRequest struct {
	ID         string  `uri:"id" binding:"required"`
	Title      *string `json:"title" binding:"omitempty,min=1,max=200"`
	CategoryID *string `json:"category_id" binding:"omitempty"`
	Summary    *string `json:"summary" binding:"omitempty,max=500"`
	Content    *string `json:"content" binding:"omitempty"`
	Cover      *string `json:"cover" binding:"omitempty,max=500"`
	Status     *string `json:"status" binding:"omitempty,oneof=draft published"`
}

// ArticleIDRequest 文章 ID
type ArticleIDRequest struct {
	ID string `uri:"id" binding:"required"`
}

// ListArticlesRequest 文章列表
type ListArticlesRequest struct {
	Page       int    `form:"page" binding:"omitempty,gte=1"`
	PageSize   int    `form:"page_size" binding:"omitempty,gte=1,lte=100"`
	Keyword    string `form:"keyword" binding:"omitempty,max=100"`
	CategoryID string `form:"category_id" binding:"omitempty"`
	Status     string `form:"status" binding:"omitempty,oneof=draft published"`
}

// SetDefaults 设置默认值
func (r *ListArticlesRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.PageSize < 1 || r.PageSize > 100 {
		r.PageSize = 10
	}
}

// ArticleResponse 文章详情 / 列表项
type ArticleResponse struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	CategoryID   string `json:"category_id"`
	CategoryName string `json:"category_name"`
	Summary      string `json:"summary"`
	Content      string `json:"content"`
	Cover        string `json:"cover"`
	Status       string `json:"status"`
	AuthorID     string `json:"author_id"`
	AuthorName   string `json:"author_name"`
	Views        int    `json:"views"`
	PublishedAt  string `json:"published_at"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// ArticleListResponse 文章列表（含分页与状态统计）
type ArticleListResponse struct {
	Page           int                `json:"page"`
	PageSize       int                `json:"page_size"`
	Total          int64              `json:"total"`
	PublishedCount int64              `json:"published_count"`
	DraftCount     int64              `json:"draft_count"`
	List           []*ArticleResponse `json:"list"`
}

// CategoryRequest 新建 / 更新分类
type CategoryRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=50"`
	Description string `json:"description" binding:"omitempty,max=255"`
	Sort        int    `json:"sort" binding:"omitempty,gte=0,lte=9999"`
}

// UpdateCategoryRequest 更新分类
type UpdateCategoryRequest struct {
	ID          string  `uri:"id" binding:"required"`
	Name        *string `json:"name" binding:"omitempty,min=1,max=50"`
	Description *string `json:"description" binding:"omitempty,max=255"`
	Sort        *int    `json:"sort" binding:"omitempty,gte=0,lte=9999"`
}

// CategoryIDRequest 分类 ID
type CategoryIDRequest struct {
	ID string `uri:"id" binding:"required"`
}

// CategoryResponse 分类
type CategoryResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Sort         int    `json:"sort"`
	ArticleCount int64  `json:"article_count"`
	CreatedAt    string `json:"created_at"`
}
