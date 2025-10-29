package rename

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// RenameResult 重命名结果
type RenameResult struct {
	Success      bool      `json:"success"`       // 是否成功
	OriginalPath string    `json:"original_path"` // 原文件路径
	NewPath      string    `json:"new_path"`      // 新文件路径
	BackupPath   string    `json:"backup_path"`   // 备份文件路径
	Error        string    `json:"error"`         // 错误信息
	Timestamp    time.Time `json:"timestamp"`     // 操作时间
}

// RenameLog 重命名日志
type RenameLog struct {
	SessionID    string         `json:"session_id"`    // 会话ID
	StartTime    time.Time      `json:"start_time"`    // 开始时间
	EndTime      time.Time      `json:"end_time"`      // 结束时间
	TotalFiles   int            `json:"total_files"`   // 总文件数
	SuccessCount int            `json:"success_count"` // 成功数量
	ErrorCount   int            `json:"error_count"`   // 错误数量
	BackupDir    string         `json:"backup_dir"`    // 备份目录（历史字段，现按文件记录）
	Results      []RenameResult `json:"results"`       // 详细结果
}

// ExecuteRename 执行重命名操作
func ExecuteRename(files []FileInfo, previews []string, backup bool) (*RenameLog, error) {
	if len(files) != len(previews) {
		return nil, fmt.Errorf("文件数量与预览名数量不匹配")
	}

	// 创建日志
	log := &RenameLog{
		SessionID:    generateSessionID(),
		StartTime:    time.Now(),
		TotalFiles:   len(files),
		SuccessCount: 0,
		ErrorCount:   0,
		Results:      make([]RenameResult, 0, len(files)),
	}

	// 不再使用统一备份目录，改为备份到各自文件目录下的 backup_YYYYMMDD 子目录

	// 执行重命名
	for i, file := range files {
		result := RenameResult{
			OriginalPath: file.Path,
			NewPath:      filepath.Join(filepath.Dir(file.Path), previews[i]),
			Timestamp:    time.Now(),
		}

		// 检查新文件是否已存在
		if _, err := os.Stat(result.NewPath); err == nil {
			// 文件已存在，生成唯一名称
			result.NewPath = generateUniquePath(result.NewPath)
		}

		// 创建备份（如果需要）到当前文件所在目录
		if backup {
			backupPath, err := createBackupToSameDir(file.Path)
			if err != nil {
				result.Error = fmt.Sprintf("创建备份失败: %v", err)
				result.Success = false
				log.ErrorCount++
			} else {
				result.BackupPath = backupPath
			}
		}

		// 执行重命名
		if result.Error == "" {
			if err := os.Rename(file.Path, result.NewPath); err != nil {
				result.Error = fmt.Sprintf("重命名失败: %v", err)
				result.Success = false
				log.ErrorCount++
			} else {
				result.Success = true
				log.SuccessCount++
			}
		}

		log.Results = append(log.Results, result)
	}

	log.EndTime = time.Now()

	// 保存日志
	if err := saveRenameLog(log); err != nil {
		fmt.Printf("警告: 无法保存重命名日志: %v\n", err)
	}

	return log, nil
}

// generateSessionID 生成会话ID
func generateSessionID() string {
	return fmt.Sprintf("rename_%d", time.Now().Unix())
}

// createBackupToSameDir 在源文件目录下创建备份文件，路径为 <dir>/backup_YYYYMMDD/<filename>
func createBackupToSameDir(filePath string) (string, error) {
	dir := filepath.Dir(filePath)
	timestamp := time.Now().Format("20060102")
	backupDir := filepath.Join(dir, "backup_"+timestamp)
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return "", err
	}
	fileName := filepath.Base(filePath)
	backupPath := filepath.Join(backupDir, fileName)

	srcFile, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(backupPath)
	if err != nil {
		return "", err
	}
	defer dstFile.Close()

	if _, err = io.Copy(dstFile, srcFile); err != nil {
		return "", err
	}
	return backupPath, nil
}

// generateUniquePath 生成唯一文件路径
func generateUniquePath(originalPath string) string {
	dir := filepath.Dir(originalPath)
	ext := filepath.Ext(originalPath)
	baseName := strings.TrimSuffix(filepath.Base(originalPath), ext)

	counter := 1
	for {
		newName := fmt.Sprintf("%s_%d%s", baseName, counter, ext)
		newPath := filepath.Join(dir, newName)

		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath
		}
		counter++

		// 防止无限循环
		if counter > 9999 {
			break
		}
	}

	// 如果无法生成唯一名称，使用时间戳
	timestamp := time.Now().Format("150405")
	newName := fmt.Sprintf("%s_%s%s", baseName, timestamp, ext)
	return filepath.Join(dir, newName)
}

// saveRenameLog 保存重命名日志
func saveRenameLog(log *RenameLog) error {
	// 确保日志目录存在
	logDir := "logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return err
	}

	// 生成日志文件名
	logFileName := fmt.Sprintf("rename_log_%s.json", log.SessionID)
	logPath := filepath.Join(logDir, logFileName)

	// 保存日志
	file, err := os.Create(logPath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(log)
}

// LoadRenameLog 加载重命名日志
func LoadRenameLog(sessionID string) (*RenameLog, error) {
	logPath := filepath.Join("logs", fmt.Sprintf("rename_log_%s.json", sessionID))

	file, err := os.Open(logPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var log RenameLog
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&log); err != nil {
		return nil, err
	}

	return &log, nil
}

// ListRenameLogs 列出所有重命名日志
func ListRenameLogs() ([]string, error) {
	logDir := "logs"

	// 检查日志目录是否存在
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		return []string{}, nil
	}

	files, err := filepath.Glob(filepath.Join(logDir, "rename_log_*.json"))
	if err != nil {
		return nil, err
	}

	var sessionIDs []string
	for _, file := range files {
		baseName := filepath.Base(file)
		// 提取会话ID
		if strings.HasPrefix(baseName, "rename_log_") && strings.HasSuffix(baseName, ".json") {
			sessionID := strings.TrimPrefix(baseName, "rename_log_")
			sessionID = strings.TrimSuffix(sessionID, ".json")
			sessionIDs = append(sessionIDs, sessionID)
		}
	}

	return sessionIDs, nil
}

// UndoRename 撤销重命名操作（基于日志）
func UndoRename(sessionID string) error {
	log, err := LoadRenameLog(sessionID)
	if err != nil {
		return fmt.Errorf("无法加载重命名日志: %v", err)
	}

	// 按相反顺序撤销操作
	for i := len(log.Results) - 1; i >= 0; i-- {
		result := log.Results[i]
		if result.Success {
			// 撤销重命名
			if err := os.Rename(result.NewPath, result.OriginalPath); err != nil {
				fmt.Printf("警告: 无法撤销文件 %s: %v\n", result.NewPath, err)
			}
		}
	}

	return nil
}

// GetRenameSummary 获取重命名摘要
func GetRenameSummary(log *RenameLog) map[string]interface{} {
	summary := make(map[string]interface{})

	summary["session_id"] = log.SessionID
	summary["start_time"] = log.StartTime.Format("2006-01-02 15:04:05")
	summary["end_time"] = log.EndTime.Format("2006-01-02 15:04:05")
	summary["duration"] = log.EndTime.Sub(log.StartTime).String()
	summary["total_files"] = log.TotalFiles
	summary["success_count"] = log.SuccessCount
	summary["error_count"] = log.ErrorCount
	summary["success_rate"] = float64(log.SuccessCount) / float64(log.TotalFiles) * 100
	summary["backup_dir"] = log.BackupDir

	// 错误统计
	errorTypes := make(map[string]int)
	for _, result := range log.Results {
		if !result.Success && result.Error != "" {
			errorTypes[result.Error]++
		}
	}
	summary["error_types"] = errorTypes

	return summary
}
