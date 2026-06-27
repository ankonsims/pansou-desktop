//go:build windows && !webonly

package main

import (
	"syscall"
	"unsafe"

	webview "github.com/jchv/go-webview2"
)

// setDPIAware 声明进程为高 DPI 感知，避免窗口被系统拉伸发虚
func setDPIAware() {
	user32 := syscall.NewLazyDLL("user32.dll")
	if p := user32.NewProc("SetProcessDpiAwarenessContext"); p.Find() == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
		if r, _, _ := p.Call(^uintptr(3)); r != 0 {
			return
		}
	}
	if p := user32.NewProc("SetProcessDPIAware"); p.Find() == nil {
		p.Call()
	}
}

// openWindow 用 WebView2 打开原生窗口，阻塞直到窗口关闭。返回 false 表示创建失败
func openWindow(pageURL string) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			ok = false
		}
	}()
	w := webview.NewWithOptions(webview.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		WindowOptions: webview.WindowOptions{
			Title:  "PanSou 网盘搜索",
			Width:  1240,
			Height: 880,
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		return false
	}
	defer w.Destroy()
	if hwnd := w.Window(); hwnd != nil {
		setDarkTitleBar(uintptr(hwnd))
	}
	w.Navigate(pageURL)
	w.Run()
	return true
}

// setDarkTitleBar 把窗口标题栏改成深色，匹配应用主题（Win10 1903+/Win11）
func setDarkTitleBar(hwnd uintptr) {
	dwm := syscall.NewLazyDLL("dwmapi.dll")
	set := dwm.NewProc("DwmSetWindowAttribute")
	// DWMWA_USE_IMMERSIVE_DARK_MODE = 20：开启深色标题栏
	dark := int32(1)
	set.Call(hwnd, 20, uintptr(unsafe.Pointer(&dark)), unsafe.Sizeof(dark))
	// DWMWA_CAPTION_COLOR = 35：标题栏背景色（Win11），COLORREF=0x00BBGGRR，对应 #0d0f14
	caption := uint32(0x00140F0D)
	set.Call(hwnd, 35, uintptr(unsafe.Pointer(&caption)), unsafe.Sizeof(caption))
	// DWMWA_TEXT_COLOR = 36：标题文字色（浅灰）
	text := uint32(0x00E1ECE9)
	set.Call(hwnd, 36, uintptr(unsafe.Pointer(&text)), unsafe.Sizeof(text))
}
