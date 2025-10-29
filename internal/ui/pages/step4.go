package pages

import (
	"fmt"
	"fyne-renamer/internal/rename"
	"fyne-renamer/internal/state"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Step4 步骤4：预览与重命名
type Step4 struct {
	app    fyne.App
	window fyne.Window
	state  *state.AppState
	onNext func()
	onBack func()

	// UI控件
	previewList *widget.List
	backupCheck *widget.Check
	progressBar *widget.ProgressBar
	statusLabel *widget.Label
	countLabel  *widget.Label

	// 预览数据
	previews []string
}

// NewStep4 创建步骤4实例
func NewStep4(app fyne.App, window fyne.Window, state *state.AppState, onNext, onBack func()) *Step4 {
	return &Step4{
		app:    app,
		window: window,
		state:  state,
		onNext: onNext,
		onBack: onBack,
	}
}

// Create 创建步骤4的UI
func (s *Step4) Create() fyne.CanvasObject {
	// 主标题
	title := widget.NewLabel("预览与重命名")
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter

	// 说明文字
	description := widget.NewLabel("预览新文件名，确认无误后执行重命名操作。")
	description.Alignment = fyne.TextAlignCenter
	description.Wrapping = fyne.TextWrapWord

	// 修改数量统计
	s.countLabel = widget.NewLabel("")
	s.countLabel.Alignment = fyne.TextAlignCenter

	// 生成预览
	s.generatePreviews()

	// 创建预览列表
	s.createPreviewList()

	// 备份选项
	s.backupCheck = widget.NewCheck("创建备份副本", nil)
	s.backupCheck.SetChecked(s.state.Settings.CreateBackup)

	// 进度条
	s.progressBar = widget.NewProgressBar()
	s.progressBar.Hide()

	// 状态标签
	s.statusLabel = widget.NewLabel("")
	s.statusLabel.Alignment = fyne.TextAlignCenter

	// 创建按钮并设置大小
	prevButton := widget.NewButton("上一步", s.onBack)
	regenerateButton := widget.NewButton("重新生成预览", s.regeneratePreviews)
	executeButton := widget.NewButton("执行重命名", s.handleRename)

	// 使用 GridWrap 控制按钮大小（较长的按钮使用更大的宽度）
	buttonSize := fyne.NewSize(90, 32)
	largeButtonSize := fyne.NewSize(130, 32)
	prevButtonWrap := container.NewGridWrap(buttonSize, prevButton)
	regenerateButtonWrap := container.NewGridWrap(largeButtonSize, regenerateButton)
	executeButtonWrap := container.NewGridWrap(largeButtonSize, executeButton)

	// 按钮容器：使用两个 Spacer 让按钮居中
	buttonContainer := container.NewHBox(
		layout.NewSpacer(),
		prevButtonWrap,
		regenerateButtonWrap,
		executeButtonWrap,
		layout.NewSpacer(),
	)

	// 居中显示主要内容（增大预览列表的高度）
	listScroll := container.NewScroll(s.previewList)
	listScroll.SetMinSize(fyne.NewSize(800, 450)) // 设置预览列表的最小尺寸

	mainContainer := container.NewVBox(
		layout.NewSpacer(),
		title,
		layout.NewSpacer(),
		description,
		s.countLabel,
		layout.NewSpacer(),
		container.NewCenter(listScroll),
		layout.NewSpacer(),
		container.NewCenter(s.backupCheck),
		layout.NewSpacer(),
		container.NewCenter(s.progressBar),
		container.NewCenter(s.statusLabel),
		layout.NewSpacer(),
		container.NewCenter(buttonContainer),
	)

	return mainContainer
}

// generatePreviews 生成预览
func (s *Step4) generatePreviews() {
	// 转换文件信息
	files := make([]rename.FileInfo, len(s.state.Files))
	for i, file := range s.state.Files {
		files[i] = rename.FileInfo{
			Path:      file.Path,
			Name:      file.Name,
			Extension: file.Extension,
			IsLeader:  file.IsLeader,
			Thumbnail: file.Thumbnail,
			Size:      file.Size,
			ModTime:   file.ModTime,
		}
	}

	// 转换表单数据
	formData := rename.FormData{
		Date:          s.state.Form.Date,
		Theme:         s.state.Form.Theme,
		Type:          s.state.Form.Type,
		Location:      s.state.Form.Location,
		Author:        s.state.Form.Author,
		IncludeLeader: s.state.Form.IncludeLeader,
		LeaderName:    s.state.Form.LeaderName,
	}

	// 生成预览
	s.previews = rename.GenerateAllPreviews(files, formData)
	// 更新修改数量
	changed := 0
	for i, f := range s.state.Files {
		if i < len(s.previews) && s.previews[i] != f.Name {
			changed++
		}
	}
	if s.countLabel != nil {
		s.countLabel.SetText(fmt.Sprintf("本次将修改 %d 个文件", changed))
	}
}

// createPreviewList 创建预览列表
func (s *Step4) createPreviewList() {
	s.previewList = widget.NewList(
		func() int {
			return len(s.state.Files)
		},
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewLabel(""),  // 原文件名
				widget.NewLabel("→"), // 箭头
				widget.NewLabel(""),  // 新文件名
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < len(s.state.Files) && id < len(s.previews) {
				container := obj.(*fyne.Container)

				// 原文件名
				originalLabel := container.Objects[0].(*widget.Label)
				originalLabel.SetText(s.state.Files[id].Name)

				// 新文件名
				newLabel := container.Objects[2].(*widget.Label)
				newLabel.SetText(s.previews[id])
				newLabel.TextStyle = fyne.TextStyle{Bold: true}
			}
		},
	)
	// 点击行预览原图
	s.previewList.OnSelected = func(id widget.ListItemID) {
		if id >= 0 && id < len(s.state.Files) {
			img := canvas.NewImageFromFile(s.state.Files[id].Path)
			img.FillMode = canvas.ImageFillContain
			img.SetMinSize(fyne.NewSize(900, 650))
			dialog.ShowCustom("图片预览", "关闭", container.NewCenter(img), s.window)
		}
	}
}

// regeneratePreviews 重新生成预览
func (s *Step4) regeneratePreviews() {
	s.generatePreviews()
	s.previewList.Refresh()
	s.statusLabel.SetText("预览已更新")
}

// handleRename 处理重命名操作
func (s *Step4) handleRename() {
	// 确认对话框
	dialog.ShowConfirm("确认重命名",
		"确定要执行重命名操作吗？此操作不可撤销。",
		func(confirmed bool) {
			if confirmed {
				s.executeRename()
			}
		}, s.window)
}

// executeRename 执行重命名
func (s *Step4) executeRename() {
	// 显示进度条
	s.progressBar.Show()
	s.progressBar.SetValue(0)
	s.statusLabel.SetText("正在执行重命名...")

	// 异步执行重命名
	go func() {
		// 转换文件信息
		files := make([]rename.FileInfo, len(s.state.Files))
		for i, file := range s.state.Files {
			files[i] = rename.FileInfo{
				Path:      file.Path,
				Name:      file.Name,
				Extension: file.Extension,
				IsLeader:  file.IsLeader,
				Thumbnail: file.Thumbnail,
				Size:      file.Size,
				ModTime:   file.ModTime,
			}
		}

		// 执行重命名
		log, err := rename.ExecuteRename(files, s.previews, s.backupCheck.Checked)

		// 更新UI
		s.progressBar.Hide()

		if err != nil {
			s.statusLabel.SetText("重命名失败: " + err.Error())
			dialog.ShowError(err, s.window)
			return
		}

		// 显示成功信息
		summary := rename.GetRenameSummary(log)
		successMsg := fmt.Sprintf("重命名完成！\n成功: %d 个文件\n失败: %d 个文件",
			summary["success_count"], summary["error_count"])

		if backupDir, ok := summary["backup_dir"].(string); ok && backupDir != "" {
			successMsg += "\n备份目录: " + backupDir
		}

		s.statusLabel.SetText("重命名完成")

		// 显示成功对话框，完成后重置并返回首页
		dialog.ShowInformation("重命名完成", successMsg, s.window)

		// 清理缩略图缓存
		s.cleanupThumbnails()

		// 重置并返回首页
		s.onNext()
	}()
}

// cleanupThumbnails 清理缩略图缓存
func (s *Step4) cleanupThumbnails() {
	// 使用内置的 os.RemoveAll 删除 thumbnails 目录
	err := os.RemoveAll("thumbnails")
	if err != nil {
		fmt.Printf("清理缩略图失败: %v\n", err)
	} else {
		fmt.Println("缩略图缓存已清理")
	}
}

// Refresh 刷新预览
func (s *Step4) Refresh() {
	s.generatePreviews()
	s.previewList.Refresh()
}

// LoadFormData 加载表单数据
func (s *Step4) LoadFormData() {
	// 重新生成预览
	s.Refresh()
}

// ResetForm 重置表单
func (s *Step4) ResetForm() {
	s.previews = []string{}
	s.previewList.Refresh()
	s.statusLabel.SetText("")
}

// GetFormData 获取表单数据
func (s *Step4) GetFormData() state.FormData {
	return s.state.Form
}

// ShowProgress 显示进度
func (s *Step4) ShowProgress(progress float64, message string) {
	s.progressBar.SetValue(progress)
	s.statusLabel.SetText(message)
}

// HideProgress 隐藏进度
func (s *Step4) HideProgress() {
	s.progressBar.Hide()
}
