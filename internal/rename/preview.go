package rename

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// FormData 表单数据结构（与 state 包中的结构相同）
type FormData struct {
	Date          string `json:"date"`           // 日期 YYYY-MM-DD
	Theme         string `json:"theme"`          // 主题
	Type          string `json:"type"`           // 类型
	Location      string `json:"location"`       // 地点
	Author        string `json:"author"`         // 作者
	IncludeLeader bool   `json:"include_leader"` // 是否包含主要领导信息
	LeaderName    string `json:"leader_name"`    // 主要领导姓名
}

// FileInfo 文件信息结构（与 state 包中的结构相同）
type FileInfo struct {
	Path        string    `json:"path"`         // 文件完整路径
	Name        string    `json:"name"`         // 文件名（不含路径）
	Extension   string    `json:"extension"`    // 文件扩展名
	IsLeader    bool      `json:"is_leader"`    // 是否标记为领导照片
	Thumbnail   string    `json:"thumbnail"`    // 缩略图路径
	Size        int64     `json:"size"`         // 文件大小（字节）
	ModTime     time.Time `json:"mod_time"`     // 修改时间
}

// GenerateNewName 根据表单与序号生成新文件名
func GenerateNewName(file FileInfo, form FormData, index int, isLeader bool) string {
	// 验证输入
	if form.Date == "" || form.Theme == "" || form.Type == "" || 
	   form.Location == "" || form.Author == "" {
		return file.Name // 如果必填项为空，返回原文件名
	}

	// 清理输入，移除非法字符
	date := sanitizeFilename(form.Date)
	theme := sanitizeFilename(form.Theme)
	fileType := sanitizeFilename(form.Type)
	location := sanitizeFilename(form.Location)
	author := sanitizeFilename(form.Author)
	leaderName := sanitizeFilename(form.LeaderName)

	// 生成序号（3位补零）
	sequence := fmt.Sprintf("%03d", index+1)

	// 构建文件名
	var newName string
	if form.IncludeLeader && isLeader && leaderName != "" {
		// 包含领导信息：YYYY-MM-DD_主题_类型_地点_领导姓名_作者_序号.扩展名
		newName = fmt.Sprintf("%s_%s_%s_%s_%s_%s_%s%s",
			date, theme, fileType, location, leaderName, author, sequence, file.Extension)
	} else {
		// 基本格式：YYYY-MM-DD_主题_类型_地点_作者_序号.扩展名
		newName = fmt.Sprintf("%s_%s_%s_%s_%s_%s%s",
			date, theme, fileType, location, author, sequence, file.Extension)
	}

	return newName
}

// GenerateAllPreviews 为所有文件生成预览名
func GenerateAllPreviews(files []FileInfo, form FormData) []string {
	previews := make([]string, len(files))
	
	for i, file := range files {
		previews[i] = GenerateNewName(file, form, i, file.IsLeader)
	}
	
	return previews
}

// sanitizeFilename 清理文件名，移除非法字符
func sanitizeFilename(name string) string {
	// Windows 和 Linux 都不允许的字符
	illegalChars := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"}
	
	// 替换非法字符为下划线
	for _, char := range illegalChars {
		name = strings.ReplaceAll(name, char, "_")
	}
	
	// 移除首尾空格
	name = strings.TrimSpace(name)
	
	// 如果为空，使用默认值
	if name == "" {
		name = "未命名"
	}
	
	// 限制长度（避免文件名过长）
	if len(name) > 50 {
		name = name[:50]
	}
	
	return name
}

// ValidateFormData 验证表单数据
func ValidateFormData(form FormData) []string {
	var errors []string
	
	if form.Date == "" {
		errors = append(errors, "日期不能为空")
	} else {
		// 验证日期格式
		if _, err := time.Parse("2006-01-02", form.Date); err != nil {
			errors = append(errors, "日期格式不正确，应为 YYYY-MM-DD")
		}
	}
	
	if form.Theme == "" {
		errors = append(errors, "主题不能为空")
	}
	
	if form.Type == "" {
		errors = append(errors, "类型不能为空")
	}
	
	if form.Location == "" {
		errors = append(errors, "地点不能为空")
	}
	
	if form.Author == "" {
		errors = append(errors, "作者不能为空")
	}
	
	if form.IncludeLeader && form.LeaderName == "" {
		errors = append(errors, "包含主要领导信息时，领导姓名不能为空")
	}
	
	return errors
}

// CheckNameConflicts 检查文件名冲突
func CheckNameConflicts(previews []string) map[string][]int {
	conflicts := make(map[string][]int)
	nameCount := make(map[string]int)
	
	// 统计每个名称出现的次数
	for i, name := range previews {
		nameCount[name]++
		if nameCount[name] > 1 {
			conflicts[name] = append(conflicts[name], i)
		}
	}
	
	return conflicts
}

// ResolveConflicts 解决文件名冲突
func ResolveConflicts(previews []string, strategy string) []string {
	conflicts := CheckNameConflicts(previews)
	if len(conflicts) == 0 {
		return previews
	}
	
	resolved := make([]string, len(previews))
	copy(resolved, previews)
	
	switch strategy {
	case "append":
		// 追加序号策略
		for name, indices := range conflicts {
			for i, idx := range indices {
				if i == 0 {
					continue // 第一个保持原名
				}
				// 为后续同名文件追加序号
				ext := filepath.Ext(name)
				baseName := strings.TrimSuffix(name, ext)
				resolved[idx] = fmt.Sprintf("%s_%d%s", baseName, i, ext)
			}
		}
	case "skip":
		// 跳过策略（保持原文件名）
		for name, indices := range conflicts {
			for i, idx := range indices {
				if i > 0 { // 跳过除第一个外的所有同名文件
					// 这里可以保持原文件名或添加标记
					resolved[idx] = fmt.Sprintf("跳过_%s", name)
				}
			}
		}
	case "overwrite":
		// 覆盖策略（保持原名，但会有警告）
		// 不修改文件名，但会在日志中记录
	}
	
	return resolved
}

// GetPreviewSummary 获取预览摘要信息
func GetPreviewSummary(files []FileInfo, previews []string) map[string]interface{} {
	summary := make(map[string]interface{})
	
	// 基本统计
	summary["total_files"] = len(files)
	summary["leader_files"] = 0
	summary["conflicts"] = 0
	
	// 统计领导文件数量
	for _, file := range files {
		if file.IsLeader {
			summary["leader_files"] = summary["leader_files"].(int) + 1
		}
	}
	
	// 检查冲突
	conflicts := CheckNameConflicts(previews)
	summary["conflicts"] = len(conflicts)
	
	// 文件类型统计
	typeCount := make(map[string]int)
	for _, file := range files {
		ext := strings.ToLower(file.Extension)
		typeCount[ext]++
	}
	summary["file_types"] = typeCount
	
	return summary
}
