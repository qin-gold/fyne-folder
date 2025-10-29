package main

import (
	"fyne-renamer/internal/ui"
	"fyne-renamer/internal/ui/pages"

	"fyne.io/fyne/v2"
)

func main() {
	// 创建应用实例
	app := ui.NewApp()

	// 创建步骤页面
	step1 := pages.NewStep1(app.GetApp(), app.GetWindow(), app.GetState(),
		func() { app.NextStep() },
		func() { app.PreviousStep() })

	step2 := pages.NewStep2(app.GetApp(), app.GetWindow(), app.GetState(),
		func() { app.NextStep() },
		func() { app.PreviousStep() })

	step3 := pages.NewStep3(app.GetApp(), app.GetWindow(), app.GetState(),
		func() { app.NextStep() },
		func() { app.PreviousStep() })

	step4 := pages.NewStep4(app.GetApp(), app.GetWindow(), app.GetState(),
		func() { app.ResetAndGoToFirstStep() }, // 完成重命名后重置并返回首页
		func() { app.PreviousStep() })

	// 设置步骤页面创建函数
	app.SetStepCreators(map[int]func() fyne.CanvasObject{
		1: step1.Create,
		2: step2.Create,
		3: step3.Create,
		4: step4.Create,
	})
	// 确保在设置完成后展示步骤1界面
	app.NavigateToStep(1)

	// 运行应用
	app.Run()
}
