package fs

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ScanFolder 扫描指定文件夹，过滤支持的文件扩展名
func ScanFolder(folderPath string, supportedExts []string) ([]FileInfo, error) {
	if folderPath == "" {
		return nil, fmt.Errorf("文件夹路径不能为空")
	}

	// 检查文件夹是否存在
	info, err := os.Stat(folderPath)
	if err != nil {
		return nil, fmt.Errorf("无法访问文件夹 %s: %v", folderPath, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s 不是一个文件夹", folderPath)
	}

	var files []FileInfo
	extMap := make(map[string]bool)

	// 创建扩展名映射表（转换为小写）
	for _, ext := range supportedExts {
		extMap[strings.ToLower(ext)] = true
	}

	// 只读取当前文件夹的内容，不递归子文件夹
	entries, err := os.ReadDir(folderPath)
	if err != nil {
		return nil, fmt.Errorf("无法读取文件夹 %s: %v", folderPath, err)
	}

	for _, entry := range entries {
		// 跳过目录，只处理文件
		if entry.IsDir() {
			continue
		}

		// 获取文件信息
		info, err := entry.Info()
		if err != nil {
			// 记录错误但继续处理其他文件
			fmt.Printf("警告: 无法获取文件信息 %s: %v\n", entry.Name(), err)
			continue
		}

		// 获取文件扩展名
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if !extMap[ext] {
			continue // 不支持的扩展名，跳过
		}

		// 构建完整路径
		fullPath := filepath.Join(folderPath, entry.Name())

		// 创建文件信息
		fileInfo := FileInfo{
			Path:      fullPath,
			Name:      entry.Name(),
			Extension: ext,
			IsLeader:  false, // 默认不是领导照片
			Size:      info.Size(),
			ModTime:   info.ModTime(),
		}

		files = append(files, fileInfo)
	}

	// 按文件名排序
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i].Name) < strings.ToLower(files[j].Name)
	})

	return files, nil
}

// FileInfo 文件信息结构（与 state 包中的结构相同）
type FileInfo struct {
	Path      string    `json:"path"`      // 文件完整路径
	Name      string    `json:"name"`      // 文件名（不含路径）
	Extension string    `json:"extension"` // 文件扩展名
	IsLeader  bool      `json:"is_leader"` // 是否标记为领导照片
	Thumbnail string    `json:"thumbnail"` // 缩略图路径
	Size      int64     `json:"size"`      // 文件大小（字节）
	ModTime   time.Time `json:"mod_time"`  // 修改时间
}

// GetFileSizeString 获取文件大小的可读字符串
func (f *FileInfo) GetFileSizeString() string {
	const unit = 1024
	if f.Size < unit {
		return fmt.Sprintf("%d B", f.Size)
	}
	div, exp := int64(unit), 0
	for n := f.Size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(f.Size)/float64(div), "KMGTPE"[exp])
}

// GetRelativePath 获取相对于指定文件夹的相对路径
func (f *FileInfo) GetRelativePath(baseFolder string) string {
	relPath, err := filepath.Rel(baseFolder, f.Path)
	if err != nil {
		return f.Name // 如果出错，返回文件名
	}
	return relPath
}

// IsImageFile 检查是否为图片文件
func (f *FileInfo) IsImageFile() bool {
	imageExts := []string{".jpg", ".jpeg", ".png", ".bmp", ".gif", ".tiff", ".webp"}
	ext := strings.ToLower(f.Extension)
	for _, imgExt := range imageExts {
		if ext == imgExt {
			return true
		}
	}
	return false
}

// IsVideoFile 检查是否为视频文件
func (f *FileInfo) IsVideoFile() bool {
	videoExts := []string{".mp4", ".avi", ".mov", ".mkv", ".wmv", ".flv", ".webm"}
	ext := strings.ToLower(f.Extension)
	for _, vidExt := range videoExts {
		if ext == vidExt {
			return true
		}
	}
	return false
}

// IsAudioFile 检查是否为音频文件
func (f *FileInfo) IsAudioFile() bool {
	audioExts := []string{".mp3", ".wav", ".flac", ".aac", ".ogg", ".m4a"}
	ext := strings.ToLower(f.Extension)
	for _, audExt := range audioExts {
		if ext == audExt {
			return true
		}
	}
	return false
}

// IsDocumentFile 检查是否为文档文件
func (f *FileInfo) IsDocumentFile() bool {
	docExts := []string{".pdf", ".doc", ".docx", ".txt", ".rtf", ".odt"}
	ext := strings.ToLower(f.Extension)
	for _, docExt := range docExts {
		if ext == docExt {
			return true
		}
	}
	return false
}

// GetFileTypeString 获取文件类型字符串
func (f *FileInfo) GetFileTypeString() string {
	if f.IsImageFile() {
		return "图片"
	} else if f.IsVideoFile() {
		return "视频"
	} else if f.IsAudioFile() {
		return "音频"
	} else if f.IsDocumentFile() {
		return "文档"
	}
	return "其它"
}
