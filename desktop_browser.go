//go:build !windows || webonly

package main

// 浏览器版（以及 macOS/Linux 等非 Windows 平台）：不创建原生窗口，
// runDesktop 会回退到「启动服务器 + 打开默认浏览器」。

func setDPIAware() {}

// openWindow 返回 false，表示没有原生窗口，走浏览器方案
func openWindow(pageURL string) bool { return false }
