//go:build windows

package fullscreen

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// The Win32 pieces the watch needs: the foreground window, its rectangle and
// the monitor it is on. A window counts as fullscreen when its rectangle is
// the monitor's, not the work area's, so a maximized window does not count.
const monitorDefaultToNearest = 2

type winRect struct{ Left, Top, Right, Bottom int32 }

type monitorInfo struct {
	Size    uint32
	Monitor winRect
	Work    winRect
	Flags   uint32
}

var user32 = windows.NewLazySystemDLL("user32.dll")

var (
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowRect            = user32.NewProc("GetWindowRect")
	procIsWindowVisible          = user32.NewProc("IsWindowVisible")
	procMonitorFromWindow        = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfo           = user32.NewProc("GetMonitorInfoW")
	procGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	procGetShellWindow           = user32.NewProc("GetShellWindow")
	procGetDesktopWindow         = user32.NewProc("GetDesktopWindow")
)

func rectOf(r winRect) Rect {
	return Rect{X: float64(r.Left), Y: float64(r.Top), W: float64(r.Right - r.Left), H: float64(r.Bottom - r.Top)}
}

// Active reports whether the foreground window covers its monitor. Self is
// the calling process, whose own windows never count.
func Active(_ []Display, selfPID int) (bool, error) {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return false, nil
	}
	if shell, _, _ := procGetShellWindow.Call(); hwnd == shell {
		return false, nil
	}
	if desktop, _, _ := procGetDesktopWindow.Call(); hwnd == desktop {
		return false, nil
	}
	if visible, _, _ := procIsWindowVisible.Call(hwnd); visible == 0 {
		return false, nil
	}
	var pid uint32
	procGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if int(pid) == selfPID {
		return false, nil
	}
	var wr winRect
	if ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&wr))); ok == 0 {
		return false, nil
	}
	mon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	if mon == 0 {
		return false, nil
	}
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	if ok, _, _ := procGetMonitorInfo.Call(mon, uintptr(unsafe.Pointer(&mi))); ok == 0 {
		return false, nil
	}
	wins := []window{{layer: 0, pid: int(pid), rect: rectOf(wr), hasRect: true}}
	monitor := rectOf(mi.Monitor)
	return fullscreenIn(wins, []Display{{Bounds: monitor, Work: monitor}}, selfPID), nil
}
