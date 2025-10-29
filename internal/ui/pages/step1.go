package pages

import (
	"fmt"
	"fyne-renamer/internal/fs"
	"fyne-renamer/internal/state"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Step1 步骤1：选择文件夹
type Step1 struct {
	app    fyne.App
	window fyne.Window
	state  *state.AppState
	onNext func()
	onBack func()
}

// NewStep1 创建步骤1实例
func NewStep1(app fyne.App, window fyne.Window, state *state.AppState, onNext, onBack func()) *Step1 {
	return &Step1{
		app:    app,
		window: window,
		state:  state,
		onNext: onNext,
		onBack: onBack,
	}
}

// Create 创建步骤1的UI
func (s *Step1) Create() fyne.CanvasObject {
	// 主标题
	title := widget.NewLabel("选择包含图片的文件夹")
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter

	// 说明文字
	description := widget.NewLabel("请选择包含需要重命名的图片文件夹，工具将自动扫描支持的图片格式。")
	description.Alignment = fyne.TextAlignCenter
	description.Wrapping = fyne.TextWrapWord

	// 文件夹选择按钮
	folderButton := widget.NewButton("📁 选择文件夹", s.selectFolder)
	folderButton.Importance = widget.HighImportance

	// 使用 Border 布局控制按钮宽度为70%
	folderButtonWrap := container.NewBorder(
		nil, nil,
		layout.NewSpacer(),                // 左侧15%
		layout.NewSpacer(),                // 右侧15%
		container.NewCenter(folderButton), // 中间70%居中
	)

	// 选中的文件夹路径显示
	folderPathLabel := widget.NewLabel("")
	folderPathLabel.Wrapping = fyne.TextWrapWord
	folderPathLabel.Alignment = fyne.TextAlignCenter

	// 文件信息显示
	fileInfoLabel := widget.NewLabel("")
	fileInfoLabel.Alignment = fyne.TextAlignCenter

	// 文件列表（可滚动）
	fileList := widget.NewList(
		func() int {
			return len(s.state.Files)
		},
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewIcon(nil),
				widget.NewLabel(""),
			)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < len(s.state.Files) {
				file := s.state.Files[id]
				container := obj.(*fyne.Container)

				// 设置文件图标
				icon := container.Objects[0].(*widget.Icon)
				icon.SetResource(s.getFileIcon(file.Extension))

				// 设置文件名
				label := container.Objects[1].(*widget.Label)
				label.SetText(file.Name)
			}
		},
	)

	// 更新显示的函数
	updateDisplay := func() {
		if s.state.SelectedFolder != "" {
			folderPathLabel.SetText("已选择: " + s.state.SelectedFolder)
			fileInfoLabel.SetText(s.getFileInfoText())
		} else {
			folderPathLabel.SetText("")
			fileInfoLabel.SetText("")
		}
		fileList.Refresh()
	}

	// 初始更新
	updateDisplay()

	// 重新扫描按钮
	rescanButton := widget.NewButton("🔄 重新扫描", func() {
		if s.state.SelectedFolder != "" {
			s.scanFolder(s.state.SelectedFolder, updateDisplay)
		}
	})

	// 创建上一步按钮并隐藏（因为这是第一步）
	prevButton := widget.NewButton("上一步", s.onBack)
	prevButton.Hide()

	// 下一步按钮
	nextButton := widget.NewButton("下一步", func() {
		if s.state.SelectedFolder != "" && len(s.state.Files) > 0 {
			s.onNext()
		} else {
			dialog.ShowInformation("提示", "请先选择一个包含图片的文件夹", s.window)
		}
	})

	// 使用 GridWrap 控制按钮大小
	buttonSize := fyne.NewSize(90, 32)
	prevButtonWrap := container.NewGridWrap(buttonSize, prevButton)
	nextButtonWrap := container.NewGridWrap(buttonSize, nextButton)
	rescanButtonWrap := container.NewGridWrap(buttonSize, rescanButton)

	// 按钮容器：使用两个 Spacer 让按钮居中
	buttonContainer := container.NewHBox(
		layout.NewSpacer(),
		prevButtonWrap,
		rescanButtonWrap,
		nextButtonWrap,
		layout.NewSpacer(),
	)

	// 列表滚动区域，增加可视高度
	listScroll := container.NewScroll(fileList)
	listScroll.SetMinSize(fyne.NewSize(0, 360))

	// 主容器（减少留白，移除多余的 Spacer）
	mainContainer := container.NewVBox(
		layout.NewSpacer(),
		title,
		description,
		folderButtonWrap, // 使用包装后的按钮
		folderPathLabel,
		fileInfoLabel,
		listScroll,
		layout.NewSpacer(),
		buttonContainer,
	)

	return mainContainer
}

// selectFolder 选择文件夹
func (s *Step1) selectFolder() {
	// 使用可调整大小的文件夹对话框
	fd := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			dialog.ShowError(err, s.window)
			return
		}
		if uri == nil {
			return
		}

		folderPath := uri.Path()
		s.state.SetSelectedFolder(folderPath)

		// 扫描文件夹
		s.scanFolder(folderPath, func() {
			// 更新显示
			if s.state.SelectedFolder != "" {
				// 这里需要通知父组件更新显示
				// 由于我们无法直接访问父组件的更新函数，
				// 这里可以通过回调或者事件机制来处理
			}
		})
	}, s.window)
	fd.Resize(fyne.NewSize(900, 650))
	fd.Show()
}

// scanFolder 扫描文件夹
func (s *Step1) scanFolder(folderPath string, onComplete func()) {
	// 显示加载状态
	s.state.SetStatus("正在扫描文件夹...")

	// 同步扫描，避免跨线程更新 UI
	files, err := fs.ScanFolder(folderPath, s.state.Settings.SupportedExtensions)
	if err != nil {
		dialog.ShowError(err, s.window)
		s.state.SetStatus("扫描失败")
		return
	}

	// 转换为 state.FileInfo 列表
	converted := make([]state.FileInfo, 0, len(files))
	for _, f := range files {
		converted = append(converted, state.FileInfo{
			Path:      f.Path,
			Name:      f.Name,
			Extension: f.Extension,
			IsLeader:  f.IsLeader,
			Thumbnail: f.Thumbnail,
			Size:      f.Size,
			ModTime:   f.ModTime,
		})
	}
	s.state.SetFiles(converted)
	s.state.SetStatus("扫描完成")
	onComplete()
}

// getFileInfoText 获取文件信息文本
func (s *Step1) getFileInfoText() string {
	if len(s.state.Files) == 0 {
		return "未找到支持的文件"
	}

	// 统计文件类型
	typeCount := make(map[string]int)
	for _, file := range s.state.Files {
		fileType := s.getFileTypeString(file.Extension)
		typeCount[fileType]++
	}

	// 构建信息文本
	text := "找到文件: "
	for fileType, count := range typeCount {
		text += fileType + " " + fmt.Sprintf("%d个 ", count)
	}

	return text
}

// getFileIcon 根据文件扩展名获取图标
func (s *Step1) getFileIcon(extension string) fyne.Resource {
	// 这里可以根据文件类型返回不同的图标
	// 为了简化，我们使用默认图标
	// 在实际应用中，可以加载自定义图标资源
	return nil
}

// getFileTypeString 根据扩展名返回文件类型
func (s *Step1) getFileTypeString(ext string) string {
	e := strings.ToLower(ext)
	switch e {
	case ".jpg", ".jpeg", ".png", ".bmp", ".gif", ".tiff", ".webp":
		return "图片"
	case ".mp4", ".avi", ".mov", ".mkv", ".wmv", ".flv", ".webm":
		return "视频"
	case ".mp3", ".wav", ".flac", ".aac", ".ogg", ".m4a":
		return "音频"
	case ".pdf", ".doc", ".docx", ".txt", ".rtf", ".odt":
		return "文档"
	default:
		return "其它"
	}
}
