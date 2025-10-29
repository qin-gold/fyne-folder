package ui

import (
	"fmt"
	"fyne-renamer/internal/state"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// App 应用结构
type App struct {
	app           fyne.App
	window        fyne.Window
	state         *state.AppState
	stepContainer *fyne.Container
	statusBar     *widget.Label
	fileCount     *widget.Label
	stepCreators  map[int]func() fyne.CanvasObject
	stepIndicator *fyne.Container
	stepIcons     []*widget.Icon
	stepLabels    []*widget.Label
	stepCache     map[int]fyne.CanvasObject
}

// NewApp 创建新的应用实例
func NewApp() *App {
	// 创建 Fyne 应用
	app := app.NewWithID("com.example.renamer")

	// 创建主窗口
	window := app.NewWindow("批量重命名工具")
	window.Resize(fyne.NewSize(1200, 800))
	window.CenterOnScreen()

	// 创建应用实例
	appInstance := &App{
		app:          app,
		window:       window,
		state:        state.GlobalState,
		stepCreators: make(map[int]func() fyne.CanvasObject),
		stepCache:    make(map[int]fyne.CanvasObject),
	}

	// 初始化UI
	appInstance.initUI()

	return appInstance
}

// initUI 初始化用户界面
func (a *App) initUI() {
	// 创建步骤指示器
	stepIndicatorContent := a.createStepIndicator()

	// 创建主题切换按钮
	var themeToggle *widget.Button
	themeToggle = widget.NewButton("🌙", func() {
		// 获取当前主题类型
		currentTheme := a.app.Settings().Theme()

		// 通过比较主题的名称来判断当前主题
		// theme.DarkTheme() 返回的是一个主题实例，我们需要比较实际的类型
		if a.isDarkTheme(currentTheme) {
			// 当前是暗色主题，切换到亮色主题
			a.app.Settings().SetTheme(theme.LightTheme())
			themeToggle.SetText("🌙")
		} else {
			// 当前是亮色主题，切换到暗色主题
			a.app.Settings().SetTheme(theme.DarkTheme())
			themeToggle.SetText("☀️")
		}
	})
	themeToggle.Importance = widget.LowImportance

	// 设置初始文本
	currentTheme := a.app.Settings().Theme()
	if a.isDarkTheme(currentTheme) {
		themeToggle.SetText("☀️") // 暗色主题下显示太阳图标
	} else {
		themeToggle.SetText("🌙") // 亮色主题下显示月亮图标
	}

	// 创建顶部行：左侧留白、居中步骤指示器、右侧主题切换按钮
	topRow := container.NewHBox(
		layout.NewSpacer(),
		container.NewCenter(stepIndicatorContent), // 居中的步骤指示器
		layout.NewSpacer(),
		themeToggle,
	)

	// 添加顶部留白，将图标往下推
	topSpacer := container.NewWithoutLayout()
	topSpacer.Resize(fyne.NewSize(0, 20)) // 创建20px的固定高度间隔

	topContent := container.NewVBox(
		layout.NewSpacer(),
		topRow,
		container.NewMax(topSpacer), // 添加20px间隔
	)

	// 创建步骤容器
	a.stepContainer = container.NewStack()

	// 创建状态栏
	a.createStatusBar()

	// 创建主布局
	mainContainer := container.NewBorder(
		topContent,          // 顶部：带留白的步骤指示器和主题切换
		a.createStatusBar(), // 底部：状态栏
		nil,                 // 左侧：无
		nil,                 // 右侧：无
		a.stepContainer,     // 中间：步骤内容
	)

	// 设置窗口内容
	a.window.SetContent(mainContainer)

	// 设置窗口关闭时的清理操作
	a.window.SetOnClosed(func() {
		a.cleanupThumbnails()
	})

	// 显示第一步
	a.showStep(1)
}

// createStepIndicator 创建步骤指示器
func (a *App) createStepIndicator() *fyne.Container {
	steps := []string{"选择文件夹", "填写信息", "选择主要领导", "预览与重命名"}
	a.stepIcons = make([]*widget.Icon, len(steps))
	a.stepLabels = make([]*widget.Label, len(steps))

	// 创建步骤指示器容器
	stepContainer := container.NewHBox()
	for i, name := range steps {
		// 使用 Fyne 内置图标替代圆点文本
		icon := widget.NewIcon(theme.RadioButtonIcon())
		icon.Resize(fyne.NewSize(24, 24))
		a.stepIcons[i] = icon

		label := widget.NewLabel(name)
		label.Alignment = fyne.TextAlignCenter
		a.stepLabels[i] = label

		node := container.NewVBox(container.NewCenter(icon), label)
		stepContainer.Add(node)

		// 在每个步骤之间添加箭头图标
		if i < len(steps)-1 {
			arrow := widget.NewIcon(theme.NavigateNextIcon())
			arrow.Resize(fyne.NewSize(20, 20))
			stepContainer.Add(container.NewCenter(arrow))
		}
	}
	a.updateStepIndicator()

	return stepContainer
}

// createStatusBar 创建状态栏
func (a *App) createStatusBar() *fyne.Container {
	// 状态文本
	a.statusBar = widget.NewLabel("就绪")

	// 文件计数
	a.fileCount = widget.NewLabel("文件数量: 0")
	a.fileCount.Alignment = fyne.TextAlignTrailing

	// 状态栏容器
	statusContainer := container.NewHBox(
		widget.NewLabel("状态: "),
		a.statusBar,
		layout.NewSpacer(),
		a.fileCount,
	)

	return statusContainer
}

// showStep 显示指定步骤
func (a *App) showStep(step int) {
	a.state.SetCurrentStep(step)

	// 清除当前步骤内容
	a.stepContainer.RemoveAll()

	// 根据步骤显示不同内容
	var stepContent fyne.CanvasObject

	if cached, ok := a.stepCache[step]; ok {
		stepContent = cached
	} else if creator, exists := a.stepCreators[step]; exists {
		// 首次创建并缓存，避免切换步骤导致控件状态丢失
		stepContent = creator()
		a.stepCache[step] = stepContent
	} else {
		stepContent = widget.NewLabel("未知步骤")
	}

	// 添加步骤内容
	a.stepContainer.Add(stepContent)
	a.stepContainer.Refresh()

	// 更新状态
	a.updateStatus()
	a.updateStepIndicator()
}

// updateStepIndicator 根据当前步骤更新节点高亮
func (a *App) updateStepIndicator() {
	for i := range a.stepIcons {
		if i < a.state.CurrentStep {
			// 已完成或当前步骤：使用实心圆图标（已选中状态）
			a.stepIcons[i].SetResource(theme.ConfirmIcon())
			a.stepLabels[i].TextStyle = fyne.TextStyle{Bold: true}
		} else {
			// 未完成步骤：使用空心圆图标
			a.stepIcons[i].SetResource(theme.RadioButtonIcon())
			a.stepLabels[i].TextStyle = fyne.TextStyle{}
		}
		a.stepIcons[i].Refresh()
		a.stepLabels[i].Refresh()
	}
	if a.stepIndicator != nil {
		a.stepIndicator.Refresh()
	}
}

// updateStatus 更新状态显示
func (a *App) updateStatus() {
	// 更新文件计数
	a.fileCount.SetText(fmt.Sprintf("文件数量: %d", a.state.FileCount))

	// 更新状态文本
	switch a.state.CurrentStep {
	case 1:
		if a.state.SelectedFolder != "" {
			a.statusBar.SetText("已选择文件夹")
		} else {
			a.statusBar.SetText("请选择包含图片的文件夹")
		}
	case 2:
		a.statusBar.SetText("请填写文件命名信息")
	case 3:
		if a.state.ShouldSkipStep3() {
			a.statusBar.SetText("跳过主要领导选择")
		} else {
			a.statusBar.SetText("请选择包含主要领导的照片")
		}
	case 4:
		a.statusBar.SetText("预览新文件名，确认后执行重命名")
	}
}

// Run 运行应用
func (a *App) Run() {
	a.window.ShowAndRun()
}

// GetWindow 获取主窗口
func (a *App) GetWindow() fyne.Window {
	return a.window
}

// GetState 获取应用状态
func (a *App) GetState() *state.AppState {
	return a.state
}

// UpdateFileCount 更新文件计数显示
func (a *App) UpdateFileCount() {
	a.fileCount.SetText(fmt.Sprintf("文件数量: %d", a.state.FileCount))
}

// SetStatus 设置状态文本
func (a *App) SetStatus(status string) {
	a.state.SetStatus(status)
	a.statusBar.SetText(status)
}

// NavigateToStep 导航到指定步骤
func (a *App) NavigateToStep(step int) {
	if step >= 1 && step <= 4 {
		a.showStep(step)
	}
}

// CanNavigateToNext 检查是否可以导航到下一步
func (a *App) CanNavigateToNext() bool {
	return a.state.CanProceedToNextStep()
}

// CanNavigateToPrevious 检查是否可以导航到上一步
func (a *App) CanNavigateToPrevious() bool {
	return a.state.CurrentStep > 1
}

// NextStep 进入下一步
func (a *App) NextStep() {
	if a.CanNavigateToNext() {
		nextStep := a.state.CurrentStep + 1

		// 如果下一步是步骤3且应该跳过，则直接到步骤4
		if nextStep == 3 && a.state.ShouldSkipStep3() {
			nextStep = 4
		}

		a.NavigateToStep(nextStep)
	}
}

// PreviousStep 返回上一步
func (a *App) PreviousStep() {
	if a.CanNavigateToPrevious() {
		prevStep := a.state.CurrentStep - 1

		// 如果当前是步骤4且步骤3被跳过，则直接到步骤2
		if a.state.CurrentStep == 4 && a.state.ShouldSkipStep3() {
			prevStep = 2
		}

		a.NavigateToStep(prevStep)
	}
}

// SetStepCreators 设置步骤页面创建器
func (a *App) SetStepCreators(creators map[int]func() fyne.CanvasObject) {
	a.stepCreators = creators
}

// GetApp 获取 Fyne 应用实例
func (a *App) GetApp() fyne.App {
	return a.app
}

// cleanupThumbnails 清理缩略图缓存
func (a *App) cleanupThumbnails() {
	// 使用内置的 os.RemoveAll 删除 thumbnails 目录
	err := os.RemoveAll("thumbnails")
	if err != nil {
		fmt.Printf("清理缩略图失败: %v\n", err)
	} else {
		fmt.Println("缩略图缓存已清理")
	}
}

// ResetAndGoToFirstStep 重置状态并返回首页
func (a *App) ResetAndGoToFirstStep() {
	// 重置应用状态
	a.state.Reset()

	// 清除步骤缓存
	a.stepCache = make(map[int]fyne.CanvasObject)

	// 导航到第一步
	a.NavigateToStep(1)

	// 更新状态
	a.updateStatus()
}

// isDarkTheme 判断当前主题是否为暗色主题
func (a *App) isDarkTheme(t fyne.Theme) bool {
	// 通过获取背景色来判断是否为暗色主题
	// 暗色主题的背景色通常是黑色或深灰色
	backgroundColor := t.Color(theme.ColorNameBackground, theme.VariantDark)

	// 如果背景色的 R, G, B 值都很低（小于128），则认为是暗色主题
	r, g, b, _ := backgroundColor.RGBA()
	return (r < 0x8000) && (g < 0x8000) && (b < 0x8000)
}
