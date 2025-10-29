package pages

import (
	"fmt"
	"fyne-renamer/internal/image"
	"fyne-renamer/internal/state"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Step3 步骤3：选择主要领导（含照片预览）
type Step3 struct {
	app    fyne.App
	window fyne.Window
	state  *state.AppState
	onNext func()
	onBack func()

	// UI控件
	leaderNameEntry *widget.SelectEntry
	fileGrid        *fyne.Container
	thumbnailGen    *image.ThumbnailGenerator

	// 文件项控件映射
	fileCheckboxes map[int]*widget.Check
}

// NewStep3 创建步骤3实例
func NewStep3(app fyne.App, window fyne.Window, state *state.AppState, onNext, onBack func()) *Step3 {
	// 创建缩略图生成器
	thumbnailGen := image.NewThumbnailGenerator("thumbnails", state.Settings.ThumbnailSize)

	return &Step3{
		app:            app,
		window:         window,
		state:          state,
		onNext:         onNext,
		onBack:         onBack,
		thumbnailGen:   thumbnailGen,
		fileCheckboxes: make(map[int]*widget.Check),
	}
}

// Create 创建步骤3的UI
func (s *Step3) Create() fyne.CanvasObject {
	// 主标题
	title := widget.NewLabel("选择主要领导")
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter

	// 说明文字
	description := widget.NewLabel("请选择包含主要领导的照片，这些照片将在文件名中包含领导姓名。")
	description.Alignment = fyne.TextAlignCenter
	description.Wrapping = fyne.TextWrapWord

	// 领导姓名输入
	leaderNameLabel := widget.NewLabel("主要领导姓名:")
	leaderNameLabel.TextStyle = fyne.TextStyle{Bold: true}

	s.leaderNameEntry = widget.NewSelectEntry([]string{"张三", "李四", "王五", "赵六"})
	s.leaderNameEntry.PlaceHolder = "例如：李四"
	s.leaderNameEntry.SetText(s.state.Form.LeaderName)

	leaderNameWrap := container.NewGridWrap(fyne.NewSize(360, 36), s.leaderNameEntry)
	leaderNameContainer := container.NewHBox(
		leaderNameLabel,
		layout.NewSpacer(),
		leaderNameWrap,
	)

	// 创建文件网格
	s.createFileGrid()

	// 创建按钮并设置大小
	prevButton := widget.NewButton("上一步", s.onBack)
	selectAllButton := widget.NewButton("全选", s.selectAll)
	selectNoneButton := widget.NewButton("全不选", s.selectNone)
	nextButton := widget.NewButton("下一步", s.handleNext)

	// 使用 GridWrap 控制按钮大小
	buttonSize := fyne.NewSize(90, 32)
	prevButtonWrap := container.NewGridWrap(buttonSize, prevButton)
	selectAllButtonWrap := container.NewGridWrap(buttonSize, selectAllButton)
	selectNoneButtonWrap := container.NewGridWrap(buttonSize, selectNoneButton)
	nextButtonWrap := container.NewGridWrap(buttonSize, nextButton)

	// 按钮容器：使用两个 Spacer 让按钮居中
	buttonContainer := container.NewHBox(
		layout.NewSpacer(),
		prevButtonWrap,
		selectAllButtonWrap,
		selectNoneButtonWrap,
		nextButtonWrap,
		layout.NewSpacer(),
	)

	// 居中显示主要内容，预览区域占屏幕高度约75%
	gridScroll := container.NewScroll(s.fileGrid)
	winSize := s.window.Canvas().Size()
	gridScroll.SetMinSize(fyne.NewSize(winSize.Width*0.8, winSize.Height*0.75))
	mainContainer := container.NewVBox(
		layout.NewSpacer(),
		title,
		layout.NewSpacer(),
		description,
		layout.NewSpacer(),
		container.NewCenter(leaderNameContainer),
		layout.NewSpacer(),
		container.NewCenter(gridScroll),
		layout.NewSpacer(),
		container.NewCenter(buttonContainer),
	)

	return mainContainer
}

// createFileGrid 创建文件网格
func (s *Step3) createFileGrid() {
	// 创建3列网格
	s.fileGrid = container.NewGridWithColumns(3)

	// 清空现有控件
	s.fileCheckboxes = make(map[int]*widget.Check)

	// 为每个文件创建预览项
	for i, file := range s.state.Files {
		fileItem := s.createFileItem(i, file)
		s.fileGrid.Add(fileItem)
	}
}

// createFileItem 创建文件预览项
func (s *Step3) createFileItem(index int, file state.FileInfo) fyne.CanvasObject {
	// 创建复选框
	checkbox := widget.NewCheck("", func(checked bool) {
		s.state.SetFileLeaderStatus(index, checked)
	})
	checkbox.SetChecked(file.IsLeader)
	s.fileCheckboxes[index] = checkbox

	// 创建缩略图
	thumbnail := s.createThumbnail(file)

	// 创建文件名标签
	fileNameLabel := widget.NewLabel(file.Name)
	fileNameLabel.Wrapping = fyne.TextWrapWord
	fileNameLabel.Alignment = fyne.TextAlignCenter

	// 创建文件信息标签
	fileInfoLabel := widget.NewLabel(s.humanSize(file.Size))
	fileInfoLabel.Alignment = fyne.TextAlignCenter

	// 文件项容器
	fileItemContainer := container.NewVBox(
		thumbnail,
		fileNameLabel,
		fileInfoLabel,
		checkbox,
	)

	// 添加边框
	borderContainer := container.NewBorder(
		nil, nil, nil, nil,
		fileItemContainer,
	)

	return borderContainer
}

// createThumbnail 创建缩略图
func (s *Step3) createThumbnail(file state.FileInfo) fyne.CanvasObject {
	// 创建占位符图片（更大尺寸）
	size := float32(s.state.Settings.ThumbnailSize)
	placeholder := canvas.NewImageFromResource(nil)
	placeholder.SetMinSize(fyne.NewSize(size, size))
	placeholder.FillMode = canvas.ImageFillContain

	// 如果是图片文件，异步加载缩略图
	if s.isImageFile(file.Extension) {
		go s.loadThumbnailAsync(file, placeholder)
	} else {
		// 非图片文件显示默认图标
		placeholder.Resource = s.getDefaultFileIcon(file.Extension)
	}

	// 点击预览：自定义可点击图片（实现 fyne.Tappable）
	timg := &tappableImage{img: placeholder, path: file.Path, win: s.window}
	timg.ExtendBaseWidget(timg)
	return timg
}

// tappableImage 渲染图片并实现 Tappable，无 hover 遮罩
type tappableImage struct {
	widget.BaseWidget
	img  *canvas.Image
	path string
	win  fyne.Window
}

func (t *tappableImage) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewMax(t.img))
}

func (t *tappableImage) Tapped(*fyne.PointEvent) {
	img := canvas.NewImageFromFile(t.path)
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(900, 650))
	dialog.ShowCustom("图片预览", "关闭", container.NewCenter(img), t.win)
}

func (t *tappableImage) TappedSecondary(*fyne.PointEvent) {}

// loadThumbnailAsync 异步加载缩略图
func (s *Step3) loadThumbnailAsync(file state.FileInfo, imageWidget *canvas.Image) {
	// 生成缩略图
	thumbnailPath, err := s.thumbnailGen.GenerateThumbnail(file.Path)
	if err != nil {
		// 加载失败，显示默认图标
		imageWidget.Resource = s.getDefaultFileIcon(file.Extension)
		imageWidget.Refresh()
		return
	}

	// 更新UI
	imageWidget.File = thumbnailPath
	imageWidget.Refresh()
}

// getDefaultFileIcon 获取默认文件图标
func (s *Step3) getDefaultFileIcon(extension string) fyne.Resource {
	// 这里可以根据文件类型返回不同的默认图标
	// 为了简化，返回nil（显示空白）
	return nil
}

// isImageFile 检查是否为图片文件
func (s *Step3) isImageFile(extension string) bool {
	imageExts := []string{".jpg", ".jpeg", ".png", ".bmp", ".gif", ".tiff", ".webp"}
	ext := strings.ToLower(extension)
	for _, imgExt := range imageExts {
		if ext == imgExt {
			return true
		}
	}
	return false
}

// selectAll 全选
func (s *Step3) selectAll() {
	for i := range s.state.Files {
		s.state.SetFileLeaderStatus(i, true)
		if checkbox, exists := s.fileCheckboxes[i]; exists {
			checkbox.SetChecked(true)
		}
	}
}

// selectNone 全不选
func (s *Step3) selectNone() {
	for i := range s.state.Files {
		s.state.SetFileLeaderStatus(i, false)
		if checkbox, exists := s.fileCheckboxes[i]; exists {
			checkbox.SetChecked(false)
		}
	}
}

// handleNext 处理下一步按钮点击
func (s *Step3) handleNext() {
	// 验证领导姓名
	if s.leaderNameEntry.Text == "" {
		dialog.ShowError(fmt.Errorf("请输入主要领导姓名"), s.window)
		return
	}

	// 保存领导姓名
	s.state.Form.LeaderName = s.leaderNameEntry.Text

	// 检查是否选择了文件
	leaderFiles := s.state.GetLeaderFiles()
	if len(leaderFiles) == 0 {
		dialog.ShowInformation("提示", "您没有选择任何包含主要领导的照片，这些照片将使用基本命名格式。", s.window)
	}

	// 进入下一步
	s.onNext()
}

// Refresh 刷新文件网格
func (s *Step3) Refresh() {
	s.createFileGrid()
}

// LoadFormData 加载表单数据
func (s *Step3) LoadFormData() {
	// 加载领导姓名
	s.leaderNameEntry.SetText(s.state.Form.LeaderName)

	// 刷新文件网格以显示正确的选择状态
	s.Refresh()
}

// ResetForm 重置表单
func (s *Step3) ResetForm() {
	s.leaderNameEntry.SetText("")

	// 清除所有选择
	for i := range s.state.Files {
		s.state.SetFileLeaderStatus(i, false)
	}

	// 刷新UI
	s.Refresh()
}

// humanSize 将字节大小转为可读字符串
func (s *Step3) humanSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

// GetFormData 获取表单数据
func (s *Step3) GetFormData() state.FormData {
	return state.FormData{
		Date:          s.state.Form.Date,
		Theme:         s.state.Form.Theme,
		Type:          s.state.Form.Type,
		Location:      s.state.Form.Location,
		Author:        s.state.Form.Author,
		IncludeLeader: s.state.Form.IncludeLeader,
		LeaderName:    s.leaderNameEntry.Text,
	}
}

// GetThumbnailGenerator 获取缩略图生成器
func (s *Step3) GetThumbnailGenerator() *image.ThumbnailGenerator {
	return s.thumbnailGen
}
