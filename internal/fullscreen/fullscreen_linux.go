//go:build linux

package fullscreen

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// The watch asks X11 two things about the active window: the EWMH fullscreen
// state, and, failing that, whether its rectangle covers a display. Native
// Wayland windows are invisible to X11, so under Wayland only XWayland apps
// are seen; there is no cross-compositor fullscreen API to do better.

const (
	// AnyPropertyType is the request type that accepts any property type.
	anyPropertyType = 0
	// IsViewable is the map state of a window that is on screen.
	isViewable = 2
)

// xWindowAttributes is Xlib's XWindowAttributes, in order and size.
type xWindowAttributes struct {
	X, Y, Width, Height                         int32
	BorderWidth, Depth                          int32
	Visual                                      uintptr
	Root                                        uintptr
	Class, BitGravity, WinGravity, BackingStore int32
	BackingPlanes, BackingPixel                 uintptr
	SaveUnder                                   int32
	Colormap                                    uintptr
	MapInstalled, MapState                      int32
	AllEventMasks, YourEventMask                int64
	DoNotPropagateMask                          int64
	OverrideRedirect                            int32
	Screen                                      uintptr
}

var x struct {
	once sync.Once
	err  error

	open  func(name uintptr) uintptr
	close func(dpy uintptr) int32
	root  func(dpy uintptr) uintptr
	atom  func(dpy uintptr, name uintptr, onlyIfExists int32) uintptr
	get   func(dpy, win, property uintptr, offset, length int64, remove int32, reqType uintptr,
		actualType *uintptr, format *int32, items, after *uint64, data *unsafe.Pointer) int32
	free       func(data uintptr) int32
	attributes func(dpy, win uintptr, attrs *xWindowAttributes) int32
	translate  func(dpy, src, dst uintptr, sx, sy int32, dx, dy *int32, child *uintptr) int32
}

// Active reports whether the active window is fullscreen. Self is the calling
// process, whose own windows never count.
func Active(displays []Display, selfPID int) (bool, error) {
	if os.Getenv("DISPLAY") == "" {
		// No X server: a Wayland session, where X11 sees nothing.
		return false, nil
	}
	if err := load(); err != nil {
		return false, err
	}
	dpy := x.open(0)
	if dpy == 0 {
		return false, nil
	}
	defer x.close(dpy)
	root := x.root(dpy)
	win := activeWindow(dpy, root)
	if win == 0 {
		return false, nil
	}
	if pid := cardinal(dpy, win, "_NET_WM_PID"); pid != 0 && int(pid) == selfPID {
		return false, nil
	}
	if hasAtom(dpy, win, "_NET_WM_STATE", "_NET_WM_STATE_FULLSCREEN") {
		return true, nil
	}
	return rectCoversDisplay(dpy, win, root, displays), nil
}

// activeWindow reads the window manager's _NET_ACTIVE_WINDOW.
func activeWindow(dpy, root uintptr) uintptr {
	return cardinal(dpy, root, "_NET_ACTIVE_WINDOW")
}

// cardinal reads the first number of a property, 0 when it is absent.
func cardinal(dpy, win uintptr, name string) uintptr {
	data, items := property(dpy, win, name)
	if data == nil || items == 0 {
		return 0
	}
	defer x.free(uintptr(data))
	return uintptr(*(*uint64)(data))
}

// hasAtom reports whether a window property of atoms contains want.
func hasAtom(dpy, win uintptr, name, want string) bool {
	data, items := property(dpy, win, name)
	if data == nil || items == 0 {
		return false
	}
	defer x.free(uintptr(data))
	wanted := atom(dpy, want)
	if wanted == 0 {
		return false
	}
	for i := uint64(0); i < items; i++ {
		if uintptr(*(*uint64)(unsafe.Add(data, int(i)*8))) == wanted {
			return true
		}
	}
	return false
}

// property reads a window property as longs, and returns Xlib's buffer and
// how many items it holds; zero when there is none. The caller frees the
// buffer.
func property(dpy, win uintptr, name string) (unsafe.Pointer, uint64) {
	prop := atom(dpy, name)
	if prop == 0 {
		return nil, 0
	}
	var (
		actualType uintptr
		format     int32
		items      uint64
		after      uint64
		data       unsafe.Pointer
	)
	if x.get(dpy, win, prop, 0, 16, 0, anyPropertyType, &actualType, &format, &items, &after, &data) != 0 {
		return nil, 0
	}
	if format != 32 || items == 0 {
		if data != nil {
			x.free(uintptr(data))
		}
		return nil, 0
	}
	return data, items
}

// rectCoversDisplay is the fallback for a window without the EWMH state: it is
// fullscreen when it is viewable and covers a display.
func rectCoversDisplay(dpy, win, root uintptr, displays []Display) bool {
	var attrs xWindowAttributes
	if x.attributes(dpy, win, &attrs) == 0 || attrs.MapState != isViewable {
		return false
	}
	var rx, ry int32
	var child uintptr
	if x.translate(dpy, win, root, 0, 0, &rx, &ry, &child) == 0 {
		return false
	}
	r := Rect{X: float64(rx), Y: float64(ry), W: float64(attrs.Width), H: float64(attrs.Height)}
	for _, d := range displays {
		if matchesRect(r, d.Bounds) {
			return true
		}
	}
	return false
}

// atom interns a name for this connection, 0 when Xlib fails.
func atom(dpy uintptr, name string) uintptr {
	b := append([]byte(name), 0)
	a := x.atom(dpy, uintptr(unsafe.Pointer(&b[0])), 0)
	runtime.KeepAlive(b)
	return a
}

// load binds libX11 once.
func load() (err error) {
	x.once.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				x.err = fmt.Errorf("load libX11: %v", r)
			}
		}()
		handle, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			x.err = fmt.Errorf("open libX11: %w", err)
			return
		}
		purego.RegisterLibFunc(&x.open, handle, "XOpenDisplay")
		purego.RegisterLibFunc(&x.close, handle, "XCloseDisplay")
		purego.RegisterLibFunc(&x.root, handle, "XDefaultRootWindow")
		purego.RegisterLibFunc(&x.atom, handle, "XInternAtom")
		purego.RegisterLibFunc(&x.get, handle, "XGetWindowProperty")
		purego.RegisterLibFunc(&x.free, handle, "XFree")
		purego.RegisterLibFunc(&x.attributes, handle, "XGetWindowAttributes")
		purego.RegisterLibFunc(&x.translate, handle, "XTranslateCoordinates")
	})
	return x.err
}
