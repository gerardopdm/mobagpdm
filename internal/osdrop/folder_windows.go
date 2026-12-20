//go:build windows

package osdrop

import (
	"net/url"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
)

var (
	user32              = windows.NewLazySystemDLL("user32.dll")
	procGetCursorPos    = user32.NewProc("GetCursorPos")
	procWindowFromPoint = user32.NewProc("WindowFromPoint")
	procGetClassNameW   = user32.NewProc("GetClassNameW")
	procGetParent       = user32.NewProc("GetParent")
)

type point struct {
	X, Y int32
}

var desktopClasses = map[string]bool{
	"Progman": true,
	"WorkerW": true,
}

// FolderAtCursor devuelve la carpeta del Explorador o el Escritorio bajo el cursor.
func FolderAtCursor() (string, bool) {
	pt, ok := cursorPoint()
	if !ok {
		return "", false
	}
	hwnd := windowFromPoint(pt)
	if hwnd == 0 {
		return "", false
	}

	chain := hwndAncestors(hwnd)
	for _, h := range chain {
		class := className(h)
		if desktopClasses[class] {
			dir, err := windows.KnownFolderPath(windows.FOLDERID_Desktop, 0)
			if err != nil || dir == "" {
				return "", false
			}
			return dir, true
		}
	}

	dir := explorerFolderForHWND(chain)
	if dir == "" {
		return "", false
	}
	return dir, true
}

func cursorPoint() (point, bool) {
	var p point
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p, r != 0
}

func windowFromPoint(p point) uintptr {
	r, _, _ := procWindowFromPoint.Call(*(*uintptr)(unsafe.Pointer(&p)))
	return r
}

func hwndAncestors(hwnd uintptr) []uintptr {
	var chain []uintptr
	for hwnd != 0 {
		chain = append(chain, hwnd)
		r, _, _ := procGetParent.Call(hwnd)
		if r == 0 || r == hwnd {
			break
		}
		hwnd = r
	}
	return chain
}

func className(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}
	var buf [256]uint16
	n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 256)
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func explorerFolderForHWND(chain []uintptr) string {
	goruntime.LockOSThread()
	defer goruntime.UnlockOSThread()

	_ = ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject("Shell.Application")
	if err != nil {
		return ""
	}
	defer unknown.Release()

	shell, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return ""
	}
	defer shell.Release()

	winsVar, err := oleutil.GetProperty(shell, "Windows")
	if err != nil {
		return ""
	}
	defer winsVar.Clear()
	wins := winsVar.ToIDispatch()
	if wins == nil {
		return ""
	}
	defer wins.Release()

	countVar, err := oleutil.GetProperty(wins, "Count")
	if err != nil {
		return ""
	}
	defer countVar.Clear()
	count := int(countVar.Val)

	for i := 0; i < count; i++ {
		itemVar, err := oleutil.CallMethod(wins, "Item", i)
		if err != nil {
			continue
		}
		item := itemVar.ToIDispatch()
		if item == nil {
			itemVar.Clear()
			continue
		}
		dir := matchExplorerWindow(item, chain)
		item.Release()
		itemVar.Clear()
		if dir != "" {
			return dir
		}
	}
	return ""
}

func matchExplorerWindow(item *ole.IDispatch, chain []uintptr) string {
	hwndVar, err := oleutil.GetProperty(item, "HWND")
	if err != nil {
		return ""
	}
	defer hwndVar.Clear()
	explorerHWND := uintptr(hwndVar.Val)
	if explorerHWND == 0 {
		return ""
	}
	if !hwndInChain(explorerHWND, chain) {
		return ""
	}
	return shellWindowPath(item)
}

func hwndInChain(hwnd uintptr, chain []uintptr) bool {
	for _, h := range chain {
		if hwndEqual(h, hwnd) {
			return true
		}
	}
	return false
}

func hwndEqual(a, b uintptr) bool {
	if a == 0 || b == 0 {
		return false
	}
	if a == b {
		return true
	}
	return uint32(a) == uint32(b)
}

func shellWindowPath(item *ole.IDispatch) string {
	if dir := folderSelfPath(item); dir != "" {
		return dir
	}
	urlVar, err := oleutil.GetProperty(item, "LocationURL")
	if err != nil {
		return ""
	}
	defer urlVar.Clear()
	return fileURLToPath(urlVar.ToString())
}

func folderSelfPath(item *ole.IDispatch) string {
	docVar, err := oleutil.GetProperty(item, "Document")
	if err != nil {
		return ""
	}
	defer docVar.Clear()
	doc := docVar.ToIDispatch()
	if doc == nil {
		return ""
	}
	defer doc.Release()

	folderVar, err := oleutil.GetProperty(doc, "Folder")
	if err != nil {
		return ""
	}
	defer folderVar.Clear()
	folder := folderVar.ToIDispatch()
	if folder == nil {
		return ""
	}
	defer folder.Release()

	selfVar, err := oleutil.GetProperty(folder, "Self")
	if err != nil {
		return ""
	}
	defer selfVar.Clear()
	self := selfVar.ToIDispatch()
	if self == nil {
		return ""
	}
	defer self.Release()

	pathVar, err := oleutil.GetProperty(self, "Path")
	if err != nil {
		return ""
	}
	defer pathVar.Clear()
	dir := strings.TrimSpace(pathVar.ToString())
	if dir == "" || strings.Contains(dir, "::") {
		return ""
	}
	return dir
}

func fileURLToPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "file") {
		return ""
	}
	p, err := url.PathUnescape(u.Path)
	if err != nil {
		p = u.Path
	}
	if strings.HasPrefix(p, "/") && len(p) >= 3 && p[2] == ':' {
		p = p[1:]
	}
	p = filepath.FromSlash(p)
	if p == "" {
		return ""
	}
	return p
}
