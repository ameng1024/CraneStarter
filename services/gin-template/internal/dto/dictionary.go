package dto

// DictTypeResponse 字典类型
type DictTypeResponse struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Remark    string `json:"remark"`
	IsSystem  bool   `json:"is_system"`
	ItemCount int64  `json:"item_count"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ListDictTypesRequest 字典类型列表
type ListDictTypesRequest struct {
	Keyword string `form:"keyword" binding:"omitempty,max=100"`
}

// ListDictTypesResponse 字典类型列表
type ListDictTypesResponse struct {
	List []*DictTypeResponse `json:"list"`
}

// CreateDictTypeRequest 新建字典类型
type CreateDictTypeRequest struct {
	Code   string `json:"code" binding:"required,min=2,max=64"`
	Name   string `json:"name" binding:"required,min=1,max=100"`
	Remark string `json:"remark" binding:"omitempty,max=255"`
}

// UpdateDictTypeRequest 更新字典类型（code 不可改）
type UpdateDictTypeRequest struct {
	ID     string  `uri:"id" binding:"required"`
	Name   *string `json:"name" binding:"omitempty,min=1,max=100"`
	Remark *string `json:"remark" binding:"omitempty,max=255"`
}

// DictTypeIDRequest 字典类型 ID
type DictTypeIDRequest struct {
	ID string `uri:"id" binding:"required"`
}

// DictItemResponse 字典项
type DictItemResponse struct {
	ID        string `json:"id"`
	DictCode  string `json:"dict_code"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	Sort      int    `json:"sort"`
	Status    string `json:"status"`
	Color     string `json:"color"`
	Remark    string `json:"remark"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ListDictItemsRequest 字典项列表
type ListDictItemsRequest struct {
	Code    string `uri:"code" binding:"required,max=64"`
	Keyword string `form:"keyword" binding:"omitempty,max=100"`
	Status  string `form:"status" binding:"omitempty,oneof=enabled disabled"`
}

// ListDictItemsResponse 字典项列表
type ListDictItemsResponse struct {
	Code string              `json:"code"`
	Name string              `json:"name"`
	List []*DictItemResponse `json:"list"`
}

// CreateDictItemRequest 新建字典项
type CreateDictItemRequest struct {
	Code   string `uri:"code" binding:"required,max=64"`
	Label  string `json:"label" binding:"required,min=1,max=100"`
	Value  string `json:"value" binding:"required,min=1,max=100"`
	Sort   int    `json:"sort" binding:"omitempty,gte=0,lte=99999"`
	Status string `json:"status" binding:"omitempty,oneof=enabled disabled"`
	Color  string `json:"color" binding:"omitempty,max=16"`
	Remark string `json:"remark" binding:"omitempty,max=255"`
}

// UpdateDictItemRequest 更新字典项
type UpdateDictItemRequest struct {
	ID     string  `uri:"id" binding:"required"`
	Label  *string `json:"label" binding:"omitempty,min=1,max=100"`
	Value  *string `json:"value" binding:"omitempty,min=1,max=100"`
	Sort   *int    `json:"sort" binding:"omitempty,gte=0,lte=99999"`
	Status *string `json:"status" binding:"omitempty,oneof=enabled disabled"`
	Color  *string `json:"color" binding:"omitempty,max=16"`
	Remark *string `json:"remark" binding:"omitempty,max=255"`
}

// DictItemIDRequest 字典项 ID
type DictItemIDRequest struct {
	ID string `uri:"id" binding:"required"`
}

// PublicDictRequest 公开字典查询
type PublicDictRequest struct {
	Code string `uri:"code" binding:"required,max=64"`
}

// PublicDictResponse 公开字典（只含启用项）
type PublicDictResponse struct {
	Code  string            `json:"code"`
	Name  string            `json:"name"`
	Items []PublicDictEntry `json:"items"`
}

// PublicDictEntry 公开字典项
type PublicDictEntry struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Color string `json:"color"`
}
