package main

import "strings"

// Mode selection must distinguish a feature that was not initialized because
// the user chose stable mode from a feature that was attempted and failed.
// Do not infer hardware/OS capability from a disabled feature.
type displayMode string

const (
	modeStable  displayMode = "stable"
	modeFrosted displayMode = "frosted"
	modeLive    displayMode = "live"
)

func modeFromFlags(safe, native bool) displayMode {
	if safe {
		return modeStable
	}
	if native {
		return modeFrosted
	}
	return modeLive
}

func modeArgument(mode displayMode) string {
	switch mode {
	case modeFrosted:
		return "--frosted"
	case modeLive:
		return "--live"
	default:
		return "--safe"
	}
}

func activeMode(native, liquid bool) displayMode {
	if liquid {
		return modeLive
	}
	if native {
		return modeFrosted
	}
	return modeStable
}

// The status is informative, not a definitive OS capability test.
func modeDescription(requested, current displayMode) string {
	if current == requested {
		switch current {
		case modeFrosted:
			return "已启用毛玻璃：展开前采样桌面背景、柔焦模糊并覆盖半透明乳白雾面；文字和进度条保持原生清晰。为避免拖影，背景不会在窗口保持展开时持续重采样，重新悬停后刷新。"
		case modeLive:
			return "已启用实时环境响应玻璃：保持展开时自动采样面板四周的颜色，平滑更新玻璃色调，不需再次移动鼠标。为保证稳定，不会逐像素实时透视被面板遮住的内容。"
		default:
			return "已选择稳定清晰模式；此模式不会初始化背景采样或磨砂效果。"
		}
	}
	switch requested {
	case modeFrosted:
		return "毛玻璃采样未完成，已使用柔白雾面回退；面板仍可正常展开。"
	case modeLive:
		if current == modeFrosted {
			return "环境背景未能初始化，已回退至毛玻璃。主面板仍然可用。"
		}
		return "环境背景未能初始化，已回退至稳定清晰画面；主面板不受影响。"
	default:
		return "当前使用稳定清晰模式。"
	}
}

// launchModeFromArgs is the process start-up rule. With no mode flag the
// app opens in 稳定清晰. The three Chinese launcher bats pass --safe,
// --frosted or --live and still force their own mode.
func launchModeFromArgs(args []string) displayMode {
	safe, native := true, false
	for _, a := range args {
		switch {
		case strings.EqualFold(a, "--safe"):
			safe, native = true, false
		case strings.EqualFold(a, "--frosted"), strings.EqualFold(a, "--acrylic"):
			safe, native = false, true
		case strings.EqualFold(a, "--live"):
			safe, native = false, false
		}
	}
	return modeFromFlags(safe, native)
}
