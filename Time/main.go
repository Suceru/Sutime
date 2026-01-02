package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/go-vgo/robotgo"
)

// 全局变量，用于控制是否处于"鼠标暂停"状态
var mousePaused bool

// 使用PowerShell最小化所有窗口
func minimizeAllWindows() error {
	psCmd := `(New-Object -ComObject Shell.Application).MinimizeAll()`
	cmd := exec.Command("powershell", "-WindowStyle", "Hidden", "-Command", psCmd)
	return cmd.Run()
}

func main() {
	// 创建应用和窗口
	myApp := app.New()
	myWindow := myApp.NewWindow("专注倒计时器")
	myWindow.Resize(fyne.NewSize(300, 200))

	// 创建UI组件
	timeLabel := widget.NewLabel("设置倒计时（分钟）:")
	timeEntry := widget.NewEntry()
	timeEntry.SetPlaceHolder("例如: 5")

	startButton := widget.NewButton("开始倒计时", nil)
	statusLabel := widget.NewLabel("就绪")

	// 定义倒计时函数
	startTimer := func() {
		input := timeEntry.Text
		if input == "" {
			statusLabel.SetText("错误: 请输入时间")
			return
		}

		minutes, err := strconv.Atoi(input)
		if err != nil || minutes <= 0 {
			statusLabel.SetText("错误: 请输入有效的正数")
			return
		}

		duration := time.Duration(minutes) * time.Minute
		statusLabel.SetText(fmt.Sprintf("倒计时 %d 分钟开始...", minutes))

		// 使用goroutine进行倒计时，避免阻塞UI
		go func() {
			timer := time.NewTimer(duration)
			<-timer.C // 等待定时器触发
			// === 倒计时结束，执行预设操作 ===
			// 1. 使用PowerShell最小化所有窗口
			if err := minimizeAllWindows(); err != nil {
				statusLabel.SetText("最小化失败，但继续执行...")
			} else {
				statusLabel.SetText("窗口已最小化...")
			}

			// 2. 尝试"暂停"鼠标移动
			screenWidth, screenHeight := robotgo.GetScreenSize()
			centerX := screenWidth / 2
			centerY := screenHeight / 2

			robotgo.MoveMouse(centerX, centerY)
			mousePaused = true

			// 启动一个goroutine来持续修正鼠标位置
			go func() {
				for mousePaused {
					robotgo.MoveMouse(centerX, centerY)
					time.Sleep(15 * time.Millisecond)
				}
			}()

			statusLabel.SetText("时间到！窗口已最小化，鼠标锁定10秒...")

			// 3. 等待10秒
			time.Sleep(15 * time.Second)
			// 4. 恢复鼠标移动
			mousePaused = false
			myWindow.RequestFocus() // 尝试将窗口带到前台
			statusLabel.SetText("倒计时结束，已恢复。")

		}()
	}

	// 绑定按钮点击事件
	startButton.OnTapped = startTimer

	// 将组件添加到窗口容器中
	content := container.NewVBox(
		timeLabel,
		timeEntry,
		startButton,
		statusLabel,
	)
	myWindow.SetContent(content)

	// 显示并运行应用
	myWindow.ShowAndRun()
}
