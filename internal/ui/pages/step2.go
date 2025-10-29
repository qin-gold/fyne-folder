package pages

import (
	"fmt"
	"fyne-renamer/internal/state"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Step2 步骤2：填写信息
type Step2 struct {
	app    fyne.App
	window fyne.Window
	state  *state.AppState
	onNext func()
	onBack func()

	// 表单控件
	dateEntry     *widget.Entry
	themeEntry    *widget.Entry
	typeSelect    *widget.Select
	locationEntry *widget.Entry
	authorEntry   *widget.Entry
	includeLeader *widget.Check

	// 内部状态
	dateString string
}

// NewStep2 创建步骤2实例
func NewStep2(app fyne.App, window fyne.Window, state *state.AppState, onNext, onBack func()) *Step2 {
	return &Step2{
		app:    app,
		window: window,
		state:  state,
		onNext: onNext,
		onBack: onBack,
	}
}

// Create 创建步骤2的UI
func (s *Step2) Create() fyne.CanvasObject {
	// 主标题
	title := widget.NewLabel("填写文件命名信息")
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter

	// 说明文字
	description := widget.NewLabel("请填写以下信息，这些信息将用于生成新的文件名。")
	description.Alignment = fyne.TextAlignCenter
	description.Wrapping = fyne.TextWrapWord

	// 创建表单控件
	s.createFormControls()

	// 表单容器
	formContainer := s.createFormContainer()

	// 创建按钮并设置大小
	prevButton := widget.NewButton("上一步", s.onBack)
	nextButton := widget.NewButton("下一步", s.handleNext)

	// 使用 GridWrap 控制按钮大小
	buttonSize := fyne.NewSize(90, 32)
	prevButtonWrap := container.NewGridWrap(buttonSize, prevButton)
	nextButtonWrap := container.NewGridWrap(buttonSize, nextButton)

	// 按钮容器：使用两个 Spacer 让按钮居中
	buttonContainer := container.NewHBox(
		layout.NewSpacer(),
		prevButtonWrap,
		nextButtonWrap,
		layout.NewSpacer(),
	)

	// 主容器：垂直居中，表单水平居中
	mainContainer := container.NewVBox(
		layout.NewSpacer(),
		title,
		layout.NewSpacer(),
		description,
		layout.NewSpacer(),
		container.NewCenter(formContainer),
		layout.NewSpacer(),
		buttonContainer,
	)

	return mainContainer
}

// createFormControls 创建表单控件
func (s *Step2) createFormControls() {
	// 日期输入（默认今天）
	s.dateEntry = widget.NewEntry()
	s.dateEntry.SetPlaceHolder("YYYY-MM-DD")

	// 默认今天日期
	now := time.Now().Format("2006-01-02")
	s.dateString = now

	// 如果状态中没有日期或日期格式不对，使用今天的日期
	if s.state.Form.Date == "" {
		s.dateEntry.SetText(now)
	} else {
		// 验证日期格式
		if _, err := time.Parse("2006-01-02", s.state.Form.Date); err == nil {
			s.dateEntry.SetText(s.state.Form.Date)
			s.dateString = s.state.Form.Date
		} else {
			// 日期格式不正确，使用今天的日期
			s.dateEntry.SetText(now)
		}
	}

	s.dateEntry.OnChanged = func(v string) { s.dateString = v }

	// 主题输入
	s.themeEntry = widget.NewEntry()
	s.themeEntry.SetPlaceHolder("例如：防火演练")

	// 类型选择
	s.typeSelect = widget.NewSelect([]string{
		"照片", "视频", "音频", "文档", "其它",
	}, nil)
	s.typeSelect.PlaceHolder = "请选择类型"

	// 设置默认值为"照片"
	if s.state.Form.Type == "" {
		s.typeSelect.SetSelected("照片")
	} else {
		s.typeSelect.SetSelected(s.state.Form.Type)
	}

	// 地点输入
	s.locationEntry = widget.NewEntry()
	s.locationEntry.SetPlaceHolder("例如：岳阳市")

	// 作者输入
	s.authorEntry = widget.NewEntry()
	s.authorEntry.SetPlaceHolder("例如：张三")

	// 包含主要领导信息复选框
	s.includeLeader = widget.NewCheck("包含主要领导信息", nil)
	s.includeLeader.SetChecked(s.state.Form.IncludeLeader)
}

// createFormContainer 创建表单容器
func (s *Step2) createFormContainer() *fyne.Container {
	// 固定控件显示尺寸（用 GridWrap 包裹）
	entrySize := fyne.NewSize(360, 36)
	themeWrap := container.NewGridWrap(entrySize, s.themeEntry)
	typeWrap := container.NewGridWrap(entrySize, s.typeSelect)
	locationWrap := container.NewGridWrap(entrySize, s.locationEntry)
	authorWrap := container.NewGridWrap(entrySize, s.authorEntry)

	// 将日期输入框包装为固定尺寸（与其他输入框宽度一致）
	dateWrap := container.NewGridWrap(entrySize, s.dateEntry)

	// 日期行
	dateRow := container.NewHBox(
		widget.NewLabel("日期 *"),
		layout.NewSpacer(),
		dateWrap,
	)

	// 主题行
	themeRow := container.NewHBox(
		widget.NewLabel("主题 *"),
		layout.NewSpacer(),
		themeWrap,
	)

	// 类型行
	typeRow := container.NewHBox(
		widget.NewLabel("类型 *"),
		layout.NewSpacer(),
		typeWrap,
	)

	// 地点行
	locationRow := container.NewHBox(
		widget.NewLabel("地点 *"),
		layout.NewSpacer(),
		locationWrap,
	)

	// 作者行
	authorRow := container.NewHBox(
		widget.NewLabel("作者 *"),
		layout.NewSpacer(),
		authorWrap,
	)

	// 包含主要领导信息行
	leaderRow := container.NewHBox(
		s.includeLeader,
		layout.NewSpacer(),
	)

	// 表单容器（居中显示的内容）
	formContainer := container.NewVBox(
		dateRow,
		layout.NewSpacer(),
		themeRow,
		layout.NewSpacer(),
		typeRow,
		layout.NewSpacer(),
		locationRow,
		layout.NewSpacer(),
		authorRow,
		layout.NewSpacer(),
		leaderRow,
	)

	return formContainer
}

// handleNext 处理下一步按钮点击
func (s *Step2) handleNext() {
	// 验证表单
	if err := s.validateForm(); err != nil {
		dialog.ShowError(err, s.window)
		return
	}

	// 保存表单数据
	s.saveFormData()

	// 进入下一步
	s.onNext()
}

// validateForm 验证表单
func (s *Step2) validateForm() error {
	// 检查必填字段
	if s.dateString == "" {
		return fmt.Errorf("日期不能为空")
	}

	// 验证日期格式
	if _, err := time.Parse("2006-01-02", s.dateString); err != nil {
		return fmt.Errorf("日期格式不正确，应为 YYYY-MM-DD")
	}

	if s.themeEntry.Text == "" {
		return fmt.Errorf("主题不能为空")
	}

	if s.typeSelect.Selected == "" {
		return fmt.Errorf("请选择文件类型")
	}

	if s.locationEntry.Text == "" {
		return fmt.Errorf("地点不能为空")
	}

	if s.authorEntry.Text == "" {
		return fmt.Errorf("作者不能为空")
	}

	return nil
}

// saveFormData 保存表单数据
func (s *Step2) saveFormData() {
	// 更新状态中的表单数据
	formData := state.FormData{
		Date:          s.dateString,
		Theme:         s.themeEntry.Text,
		Type:          s.typeSelect.Selected,
		Location:      s.locationEntry.Text,
		Author:        s.authorEntry.Text,
		IncludeLeader: s.includeLeader.Checked,
		LeaderName:    s.state.Form.LeaderName, // 保持原有的领导姓名
	}

	s.state.UpdateForm(formData)
}

// LoadFormData 加载表单数据
func (s *Step2) LoadFormData() {
	// 从状态中加载数据到表单控件
	if s.state.Form.Date != "" {
		s.dateEntry.SetText(s.state.Form.Date)
		s.dateString = s.state.Form.Date
	}
	s.themeEntry.SetText(s.state.Form.Theme)
	s.typeSelect.SetSelected(s.state.Form.Type)
	s.locationEntry.SetText(s.state.Form.Location)
	s.authorEntry.SetText(s.state.Form.Author)
	s.includeLeader.SetChecked(s.state.Form.IncludeLeader)
}

// ResetForm 重置表单
func (s *Step2) ResetForm() {
	now := time.Now().Format("2006-01-02")
	s.dateEntry.SetText(now)
	s.dateString = now
	s.themeEntry.SetText("")
	s.typeSelect.SetSelected("")
	s.locationEntry.SetText("")
	s.authorEntry.SetText("")
	s.includeLeader.SetChecked(false)
}

// GetFormData 获取表单数据
func (s *Step2) GetFormData() state.FormData {
	return state.FormData{
		Date:          s.dateString,
		Theme:         s.themeEntry.Text,
		Type:          s.typeSelect.Selected,
		Location:      s.locationEntry.Text,
		Author:        s.authorEntry.Text,
		IncludeLeader: s.includeLeader.Checked,
		LeaderName:    s.state.Form.LeaderName,
	}
}
