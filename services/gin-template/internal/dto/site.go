package dto

// CreateSiteAssetRequest 新建站点素材
type CreateSiteAssetRequest struct {
	Position    string   `json:"position" binding:"required,max=64"`
	Type        string   `json:"type" binding:"required,oneof=banner ug"`
	Title       string   `json:"title" binding:"required,min=1,max=100"`
	Description string   `json:"description" binding:"omitempty,max=255"`
	Image       string   `json:"image" binding:"omitempty,max=500"`
	Images      []string `json:"images" binding:"omitempty,max=10,dive,max=500"`
	LinkType    string   `json:"link_type" binding:"omitempty,oneof=none url app"`
	Link        string   `json:"link" binding:"omitempty,max=500"`
	Sort        int      `json:"sort" binding:"omitempty,gte=0,lte=9999"`
	Status      string   `json:"status" binding:"omitempty,oneof=enabled disabled"`
}

// UpdateSiteAssetRequest 更新站点素材
type UpdateSiteAssetRequest struct {
	ID          string    `uri:"id" binding:"required"`
	Position    *string   `json:"position" binding:"omitempty,max=64"`
	Type        *string   `json:"type" binding:"omitempty,oneof=banner ug"`
	Title       *string   `json:"title" binding:"omitempty,min=1,max=100"`
	Description *string   `json:"description" binding:"omitempty,max=255"`
	Image       *string   `json:"image" binding:"omitempty,max=500"`
	Images      *[]string `json:"images" binding:"omitempty,max=10,dive,max=500"`
	LinkType    *string   `json:"link_type" binding:"omitempty,oneof=none url app"`
	Link        *string   `json:"link" binding:"omitempty,max=500"`
	Sort        *int      `json:"sort" binding:"omitempty,gte=0,lte=9999"`
	Status      *string   `json:"status" binding:"omitempty,oneof=enabled disabled"`
}

// SiteAssetIDRequest 站点素材 ID
type SiteAssetIDRequest struct {
	ID string `uri:"id" binding:"required"`
}

// SitePlacementRequest 站点展位查询
type SitePlacementRequest struct {
	Position string `uri:"position" binding:"required,max=64"`
}

// ListSiteAssetsRequest 站点素材列表
type ListSiteAssetsRequest struct {
	Page     int    `form:"page" binding:"omitempty,gte=1"`
	PageSize int    `form:"page_size" binding:"omitempty,gte=1,lte=100"`
	Position string `form:"position" binding:"omitempty,max=64"`
	Type     string `form:"type" binding:"omitempty,oneof=banner ug"`
	Keyword  string `form:"keyword" binding:"omitempty,max=100"`
	Status   string `form:"status" binding:"omitempty,oneof=enabled disabled"`
}

// SetDefaults 设置默认值
func (r *ListSiteAssetsRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.PageSize < 1 || r.PageSize > 100 {
		r.PageSize = 50
	}
}

// SiteAssetResponse 站点素材详情
type SiteAssetResponse struct {
	ID          string   `json:"id"`
	Position    string   `json:"position"`
	Type        string   `json:"type"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Image       string   `json:"image"`
	Images      []string `json:"images"`
	LinkType    string   `json:"link_type"`
	Link        string   `json:"link"`
	Sort        int      `json:"sort"`
	Status      string   `json:"status"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

// SiteAssetListResponse 站点素材列表
type SiteAssetListResponse struct {
	Page        int                  `json:"page"`
	PageSize    int                  `json:"page_size"`
	Total       int64                `json:"total"`
	BannerCount int64                `json:"banner_count"`
	UGCount     int64                `json:"ug_count"`
	List        []*SiteAssetResponse `json:"list"`
}

// SitePlacementResponse 展位素材（供 App 端拉取）
type SitePlacementResponse struct {
	Position string               `json:"position"`
	Banner   []*SiteAssetResponse `json:"banner"`
	UG       []*SiteAssetResponse `json:"ug"`
}
