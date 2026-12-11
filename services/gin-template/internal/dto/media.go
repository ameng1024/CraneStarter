package dto

// MediaAssetResponse 媒体素材
type MediaAssetResponse struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	URL          string `json:"url"`
	Key          string `json:"key"`
	Mime         string `json:"mime"`
	Size         int64  `json:"size"`
	Kind         string `json:"kind"`
	Scope        string `json:"scope"`
	UploaderID   string `json:"uploader_id"`
	UploaderName string `json:"uploader_name"`
	CreatedAt    string `json:"created_at"`
}

// ListMediaRequest 媒体素材列表
type ListMediaRequest struct {
	Page     int    `form:"page" binding:"omitempty,gte=1"`
	PageSize int    `form:"page_size" binding:"omitempty,gte=1,lte=100"`
	Kind     string `form:"kind" binding:"omitempty,oneof=image video file"`
	Scope    string `form:"scope" binding:"omitempty,max=32"`
	Keyword  string `form:"keyword" binding:"omitempty,max=200"`
}

// SetDefaults 设置默认值
func (r *ListMediaRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}
	if r.PageSize < 1 || r.PageSize > 100 {
		r.PageSize = 24
	}
}

// MediaStatsResponse 媒体库概览
type MediaStatsResponse struct {
	Total     int64            `json:"total"`
	Today     int64            `json:"today"`
	TotalSize int64            `json:"total_size"`
	ByKind    map[string]int64 `json:"by_kind"`
}

// ListMediaResponse 媒体素材列表
type ListMediaResponse struct {
	Page     int                    `json:"page"`
	PageSize int                    `json:"page_size"`
	Total    int64                  `json:"total"`
	Stats    *MediaStatsResponse    `json:"stats"`
	List     []*MediaAssetResponse  `json:"list"`
}

// MediaIDRequest 媒体素材 ID
type MediaIDRequest struct {
	ID string `uri:"id" binding:"required"`
}
