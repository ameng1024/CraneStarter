package dto

// UpdateAppVersionPolicyRequest 更新指定平台的版本策略
type UpdateAppVersionPolicyRequest struct {
	Platform      string `uri:"platform" binding:"required,oneof=ios android harmonyos"`
	MinVersion    string `json:"min_version" binding:"required,max=32"`
	LatestVersion string `json:"latest_version" binding:"omitempty,max=32"`
	DownloadURL   string `json:"download_url" binding:"omitempty,max=500"`
	ReleaseNote   string `json:"release_note" binding:"omitempty,max=500"`
	Enabled       bool   `json:"enabled"`
}

// CheckAppVersionRequest App 启动时检查版本
type CheckAppVersionRequest struct {
	Platform string `form:"platform" binding:"required,oneof=ios android harmonyos"`
	Version  string `form:"version" binding:"required,max=32"`
}

// AppVersionPolicyResponse 版本策略
type AppVersionPolicyResponse struct {
	ID            string `json:"id"`
	Platform      string `json:"platform"`
	MinVersion    string `json:"min_version"`
	LatestVersion string `json:"latest_version"`
	DownloadURL   string `json:"download_url"`
	ReleaseNote   string `json:"release_note"`
	Enabled       bool   `json:"enabled"`
	UpdatedAt     string `json:"updated_at"`
}

// AppVersionPolicyListResponse 版本策略列表
type AppVersionPolicyListResponse struct {
	List []*AppVersionPolicyResponse `json:"list"`
}

// AppUpdateCheckResponse App 版本检查结果
type AppUpdateCheckResponse struct {
	Platform       string `json:"platform"`
	CurrentVersion string `json:"current_version"`
	Configured     bool   `json:"configured"`
	Enabled        bool   `json:"enabled"`
	ForceUpdate    bool   `json:"force_update"`
	HasUpdate      bool   `json:"has_update"`
	MinVersion     string `json:"min_version"`
	LatestVersion  string `json:"latest_version"`
	DownloadURL    string `json:"download_url"`
	ReleaseNote    string `json:"release_note"`
}
