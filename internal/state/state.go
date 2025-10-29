package state

import (
	"time"
)

// FileInfo 文件信息结构
type FileInfo struct {
	Path      string    `json:"path"`      // 文件完整路径
	Name      string    `json:"name"`      // 文件名（不含路径）
	Extension string    `json:"extension"` // 文件扩展名
	IsLeader  bool      `json:"is_leader"` // 是否标记为领导照片
	Thumbnail string    `json:"thumbnail"` // 缩略图路径
	Size      int64     `json:"size"`      // 文件大小（字节）
	ModTime   time.Time `json:"mod_time"`  // 修改时间
}

// FormData 表单数据
type FormData struct {
	Date          string `json:"date"`           // 日期 YYYY-MM-DD
	Theme         string `json:"theme"`          // 主题
	Type          string `json:"type"`           // 类型
	Location      string `json:"location"`       // 地点
	Author        string `json:"author"`         // 作者
	IncludeLeader bool   `json:"include_leader"` // 是否包含主要领导信息
	LeaderName    string `json:"leader_name"`    // 主要领导姓名
}

// Settings 应用设置
type Settings struct {
	SupportedExtensions []string `json:"supported_extensions"` // 支持的文件扩展名
	ConflictStrategy    string   `json:"conflict_strategy"`    // 冲突处理策略
	CreateBackup        bool     `json:"create_backup"`        // 是否创建备份
	ThumbnailSize       int      `json:"thumbnail_size"`       // 缩略图尺寸
}

// AppState 全局应用状态
type AppState struct {
	CurrentStep    int        `json:"current_step"`    // 当前步骤 (1-4)
	SelectedFolder string     `json:"selected_folder"` // 选中的文件夹路径
	Files          []FileInfo `json:"files"`           // 文件列表
	Form           FormData   `json:"form"`            // 表单数据
	Settings       Settings   `json:"settings"`        // 应用设置
	Status         string     `json:"status"`          // 当前状态文本
	FileCount      int        `json:"file_count"`      // 文件数量
}

// 全局状态实例
var GlobalState = &AppState{
	CurrentStep: 1,
	Form: FormData{
		Date: time.Now().Format("2025-10-30"), // 默认今天
	},
	Settings: Settings{
		SupportedExtensions: []string{
			".jpg", ".jpeg", ".png", ".bmp", ".gif", ".tiff", // 图片
			".mp4", ".avi", ".mov", ".mkv", // 视频
			".mp3", ".wav", ".flac", // 音频
			".pdf", ".doc", ".docx", ".txt", // 文档
		},
		ConflictStrategy: "append", // 默认追加序号
		CreateBackup:     true,     // 默认创建备份
		ThumbnailSize:    480,      // 缩略图尺寸 480x480
	},
	Status:    "就绪",
	FileCount: 0,
}

// SetCurrentStep 设置当前步骤
func (s *AppState) SetCurrentStep(step int) {
	if step >= 1 && step <= 4 {
		s.CurrentStep = step
	}
}

// SetSelectedFolder 设置选中的文件夹
func (s *AppState) SetSelectedFolder(folder string) {
	s.SelectedFolder = folder
}

// SetFiles 设置文件列表
func (s *AppState) SetFiles(files []FileInfo) {
	s.Files = files
	s.FileCount = len(files)
}

// AddFile 添加文件
func (s *AppState) AddFile(file FileInfo) {
	s.Files = append(s.Files, file)
	s.FileCount = len(s.Files)
}

// ClearFiles 清空文件列表
func (s *AppState) ClearFiles() {
	s.Files = []FileInfo{}
	s.FileCount = 0
}

// SetFileLeaderStatus 设置文件是否为领导照片
func (s *AppState) SetFileLeaderStatus(index int, isLeader bool) {
	if index >= 0 && index < len(s.Files) {
		s.Files[index].IsLeader = isLeader
	}
}

// GetLeaderFiles 获取标记为领导照片的文件
func (s *AppState) GetLeaderFiles() []FileInfo {
	var leaderFiles []FileInfo
	for _, file := range s.Files {
		if file.IsLeader {
			leaderFiles = append(leaderFiles, file)
		}
	}
	return leaderFiles
}

// SetStatus 设置状态文本
func (s *AppState) SetStatus(status string) {
	s.Status = status
}

// UpdateForm 更新表单数据
func (s *AppState) UpdateForm(form FormData) {
	s.Form = form
}

// CanProceedToNextStep 检查是否可以进入下一步
func (s *AppState) CanProceedToNextStep() bool {
	switch s.CurrentStep {
	case 1:
		return s.SelectedFolder != "" && s.FileCount > 0
	case 2:
		return s.Form.Date != "" && s.Form.Theme != "" && s.Form.Type != "" &&
			s.Form.Location != "" && s.Form.Author != ""
	case 3:
		// 如果不需要包含领导信息，直接跳过
		if !s.Form.IncludeLeader {
			return true
		}
		return s.Form.LeaderName != ""
	case 4:
		return true
	default:
		return false
	}
}

// ShouldSkipStep3 检查是否应该跳过步骤3
func (s *AppState) ShouldSkipStep3() bool {
	return !s.Form.IncludeLeader
}

// Reset 重置状态（保留设置）
func (s *AppState) Reset() {
	s.CurrentStep = 1
	s.SelectedFolder = ""
	s.Files = []FileInfo{}
	s.FileCount = 0
	s.Form = FormData{
		Date: time.Now().Format("2006-01-02"),
	}
	s.Status = "就绪"
}
