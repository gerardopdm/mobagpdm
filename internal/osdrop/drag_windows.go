//go:build windows

package osdrop

import (
	goruntime "runtime"
	"sync/atomic"
	"syscall"
	"unsafe"
)

func uintptrAsPointer(u uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&u))
}

var (
	_iidIDataObject = syscall.GUID{Data1: 0x0000010e, Data2: 0x0000, Data3: 0x0000, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	_iidIDropSource = syscall.GUID{Data1: 0x00000121, Data2: 0x0000, Data3: 0x0000, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	_iidIEnumFORMATETC = syscall.GUID{Data1: 0x00000103, Data2: 0x0000, Data3: 0x0000, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
	_iidIUnknown    = syscall.GUID{Data1: 0x00000000, Data2: 0x0000, Data3: 0x0000, Data4: [8]byte{0xc0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46}}
)

const (
	cfHdrop                      = 15
	dropeffectCopy               = 1
	sOk                          = 0
	sFalse                       = 1
	eNotimpl                     = 0x80004001
	eNoInterface                 = 0x80004002
	eInvalidarg                  = 0x80070057
	eOutofmemory                 = 0x8007000E
	dragdropSDrop                = 0x00040100
	dragdropSCancel              = 0x00040101
	dragdropSUseDefaultCursors   = 0x00040102
	gmemMoveable                 = 0x0002
	gmemZeroinit                 = 0x0040
	tymedHGlobal                 = 1
	dvaspectContent              = 1
	datadirGet                   = 1
)

type formatEtc struct {
	cfFormat uint16
	ptd      unsafe.Pointer
	dwAspect uint32
	lindex   int32
	tymed    uint32
}

type stgMedium struct {
	tymed          uint32
	union          unsafe.Pointer
	pUnkForRelease unsafe.Pointer
}

type dropFiles struct {
	pFiles uint32
	pt     struct{ x, y int32 }
	fNC    int32
	fWide  int32
}

var (
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	ole32                   = syscall.NewLazyDLL("ole32.dll")
	user32Drag              = syscall.NewLazyDLL("user32.dll")
	procGlobalAlloc         = kernel32.NewProc("GlobalAlloc")
	procGlobalLock          = kernel32.NewProc("GlobalLock")
	procGlobalUnlock        = kernel32.NewProc("GlobalUnlock")
	procGlobalFree          = kernel32.NewProc("GlobalFree")
	procGlobalSize          = kernel32.NewProc("GlobalSize")
	procOleInitialize       = ole32.NewProc("OleInitialize")
	procOleUninitialize     = ole32.NewProc("OleUninitialize")
	procDoDragDrop          = ole32.NewProc("DoDragDrop")
	procGetAsyncKeyState    = user32Drag.NewProc("GetAsyncKeyState")
	procGetForegroundWindow = user32Drag.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId = user32Drag.NewProc("GetWindowThreadProcessId")
	procGetCurrentThreadId  = kernel32.NewProc("GetCurrentThreadId")
	procAttachThreadInput   = user32Drag.NewProc("AttachThreadInput")
)

const vkLButton = 0x01

var (
	dragInProgress atomic.Bool
	liveEnums      []*enumFormatEtcImpl
)

type iUnknownVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
}

type iDropSourceVtbl struct {
	iUnknownVtbl
	QueryContinueDrag uintptr
	GiveFeedback      uintptr
}

type iDataObjectVtbl struct {
	iUnknownVtbl
	GetData               uintptr
	GetDataHere           uintptr
	QueryGetData          uintptr
	GetCanonicalFormatEtc uintptr
	SetData               uintptr
	EnumFormatEtc         uintptr
	DAdvise               uintptr
	DUnadvise             uintptr
	EnumDAdvise           uintptr
}

type iEnumFORMATETCVtbl struct {
	iUnknownVtbl
	Next  uintptr
	Skip  uintptr
	Reset uintptr
	Clone uintptr
}

type iDropSourceImpl struct {
	lpVtbl *iDropSourceVtbl
	ref    uint32
}

type iDataObjectImpl struct {
	lpVtbl *iDataObjectVtbl
	ref    uint32
	hdrop  uintptr
	enums  []*enumFormatEtcImpl
}

type enumFormatEtcImpl struct {
	lpVtbl  *iEnumFORMATETCVtbl
	ref     uint32
	formats []formatEtc
	index   int
}

var (
	dropSourceVtbl iDropSourceVtbl
	dataObjectVtbl iDataObjectVtbl
	enumFmtVtbl    iEnumFORMATETCVtbl
)

func init() {
	dropSourceVtbl = iDropSourceVtbl{
		iUnknownVtbl: iUnknownVtbl{
			QueryInterface: syscall.NewCallback(dropSourceQueryInterface),
			AddRef:         syscall.NewCallback(dropSourceAddRef),
			Release:        syscall.NewCallback(dropSourceRelease),
		},
		QueryContinueDrag: syscall.NewCallback(dropSourceQueryContinueDrag),
		GiveFeedback:      syscall.NewCallback(dropSourceGiveFeedback),
	}
	dataObjectVtbl = iDataObjectVtbl{
		iUnknownVtbl: iUnknownVtbl{
			QueryInterface: syscall.NewCallback(dataObjectQueryInterface),
			AddRef:         syscall.NewCallback(dataObjectAddRef),
			Release:        syscall.NewCallback(dataObjectRelease),
		},
		GetData:               syscall.NewCallback(dataObjectGetData),
		GetDataHere:           syscall.NewCallback(comNotImpl),
		QueryGetData:          syscall.NewCallback(dataObjectQueryGetData),
		GetCanonicalFormatEtc: syscall.NewCallback(comNotImpl),
		SetData:               syscall.NewCallback(comNotImpl),
		EnumFormatEtc:         syscall.NewCallback(dataObjectEnumFormatEtc),
		DAdvise:               syscall.NewCallback(comNotImpl),
		DUnadvise:             syscall.NewCallback(comNotImpl),
		EnumDAdvise:           syscall.NewCallback(comNotImplNil),
	}
	enumFmtVtbl = iEnumFORMATETCVtbl{
		iUnknownVtbl: iUnknownVtbl{
			QueryInterface: syscall.NewCallback(enumQueryInterface),
			AddRef:         syscall.NewCallback(enumAddRef),
			Release:        syscall.NewCallback(enumRelease),
		},
		Next:  syscall.NewCallback(enumNext),
		Skip:  syscall.NewCallback(enumSkip),
		Reset: syscall.NewCallback(enumReset),
		Clone: syscall.NewCallback(enumClone),
	}
}

func guidEq(p unsafe.Pointer, want syscall.GUID) bool {
	if p == nil {
		return false
	}
	g := *(*syscall.GUID)(p)
	return g == want
}

func comNotImpl(this uintptr) uintptr { return eNotimpl }

func comNotImplNil(this uintptr, out unsafe.Pointer) uintptr {
	if out != nil {
		*(*unsafe.Pointer)(out) = nil
	}
	return eNotimpl
}

func dropSourceQueryInterface(this unsafe.Pointer, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr {
	if ppv == nil {
		return eInvalidarg
	}
	if guidEq(riid, _iidIDropSource) || guidEq(riid, _iidIUnknown) {
		*(*unsafe.Pointer)(ppv) = this
		dropSourceAddRef(this)
		return sOk
	}
	*(*unsafe.Pointer)(ppv) = nil
	return eNoInterface
}

func dropSourceAddRef(this unsafe.Pointer) uintptr {
	d := (*iDropSourceImpl)(this)
	return uintptr(atomic.AddUint32(&d.ref, 1))
}

func dropSourceRelease(this unsafe.Pointer) uintptr {
	d := (*iDropSourceImpl)(this)
	n := atomic.AddUint32(&d.ref, ^uint32(0))
	return uintptr(n)
}

func dropSourceQueryContinueDrag(this unsafe.Pointer, fEscapePressed uintptr, grfKeyState uintptr) uintptr {
	if fEscapePressed != 0 {
		return dragdropSCancel
	}
	state, _, _ := procGetAsyncKeyState.Call(vkLButton)
	if state&0x8000 == 0 {
		return dragdropSDrop
	}
	return sOk
}

func dropSourceGiveFeedback(this unsafe.Pointer, dwEffect uintptr) uintptr {
	return dragdropSUseDefaultCursors
}

func dataObjectQueryInterface(this unsafe.Pointer, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr {
	if ppv == nil {
		return eInvalidarg
	}
	if guidEq(riid, _iidIDataObject) || guidEq(riid, _iidIUnknown) {
		*(*unsafe.Pointer)(ppv) = this
		dataObjectAddRef(this)
		return sOk
	}
	*(*unsafe.Pointer)(ppv) = nil
	return eNoInterface
}

func dataObjectAddRef(this unsafe.Pointer) uintptr {
	d := (*iDataObjectImpl)(this)
	return uintptr(atomic.AddUint32(&d.ref, 1))
}

func dataObjectRelease(this unsafe.Pointer) uintptr {
	d := (*iDataObjectImpl)(this)
	n := atomic.AddUint32(&d.ref, ^uint32(0))
	if n == 0 && d.hdrop != 0 {
		procGlobalFree.Call(d.hdrop)
		d.hdrop = 0
	}
	return uintptr(n)
}

func dataObjectGetData(this unsafe.Pointer, pFormatEtcIn unsafe.Pointer, pMedium unsafe.Pointer) uintptr {
	d := (*iDataObjectImpl)(this)
	fe := (*formatEtc)(pFormatEtcIn)
	med := (*stgMedium)(pMedium)
	if fe.cfFormat != cfHdrop || fe.tymed&tymedHGlobal == 0 || d.hdrop == 0 {
		return eInvalidarg
	}
	size, _, _ := procGlobalSize.Call(d.hdrop)
	if size == 0 {
		return eOutofmemory
	}
	gh, _, _ := procGlobalAlloc.Call(gmemMoveable|gmemZeroinit, size)
	if gh == 0 {
		return eOutofmemory
	}
	src, _, _ := procGlobalLock.Call(d.hdrop)
	dst, _, _ := procGlobalLock.Call(gh)
	if src != 0 && dst != 0 {
		copy(unsafe.Slice((*byte)(uintptrAsPointer(dst)), size), unsafe.Slice((*byte)(uintptrAsPointer(src)), size))
	}
	if src != 0 {
		procGlobalUnlock.Call(d.hdrop)
	}
	if dst != 0 {
		procGlobalUnlock.Call(gh)
	}
	med.tymed = tymedHGlobal
	med.union = uintptrAsPointer(gh)
	med.pUnkForRelease = nil
	return sOk
}

func dataObjectQueryGetData(this unsafe.Pointer, pFormatEtc unsafe.Pointer) uintptr {
	fe := (*formatEtc)(pFormatEtc)
	if fe != nil && fe.cfFormat == cfHdrop && fe.tymed&tymedHGlobal != 0 {
		return sOk
	}
	return sFalse
}

func dataObjectEnumFormatEtc(this unsafe.Pointer, dwDirection uintptr, ppEnumFormatEtc unsafe.Pointer) uintptr {
	if ppEnumFormatEtc == nil {
		return eInvalidarg
	}
	if dwDirection != datadirGet {
		*(*unsafe.Pointer)(ppEnumFormatEtc) = nil
		return eNotimpl
	}
	d := (*iDataObjectImpl)(this)
	en := &enumFormatEtcImpl{
		lpVtbl: &enumFmtVtbl,
		ref:    1,
		formats: []formatEtc{{
			cfFormat: cfHdrop,
			dwAspect: dvaspectContent,
			lindex:   -1,
			tymed:    tymedHGlobal,
		}},
	}
	d.enums = append(d.enums, en)
	liveEnums = append(liveEnums, en)
	*(*unsafe.Pointer)(ppEnumFormatEtc) = unsafe.Pointer(en)
	return sOk
}

func enumQueryInterface(this unsafe.Pointer, riid unsafe.Pointer, ppv unsafe.Pointer) uintptr {
	if ppv == nil {
		return eInvalidarg
	}
	if guidEq(riid, _iidIEnumFORMATETC) || guidEq(riid, _iidIUnknown) {
		*(*unsafe.Pointer)(ppv) = this
		enumAddRef(this)
		return sOk
	}
	*(*unsafe.Pointer)(ppv) = nil
	return eNoInterface
}

func enumAddRef(this unsafe.Pointer) uintptr {
	e := (*enumFormatEtcImpl)(this)
	return uintptr(atomic.AddUint32(&e.ref, 1))
}

func enumRelease(this unsafe.Pointer) uintptr {
	e := (*enumFormatEtcImpl)(this)
	return uintptr(atomic.AddUint32(&e.ref, ^uint32(0)))
}

func enumNext(this unsafe.Pointer, celt uintptr, rgelt unsafe.Pointer, pceltFetched unsafe.Pointer) uintptr {
	e := (*enumFormatEtcImpl)(this)
	if rgelt == nil {
		return eInvalidarg
	}
	var n uint32
	sz := unsafe.Sizeof(formatEtc{})
	for n < uint32(celt) && e.index < len(e.formats) {
		*(*formatEtc)(unsafe.Add(rgelt, uintptr(n)*sz)) = e.formats[e.index]
		e.index++
		n++
	}
	if pceltFetched != nil {
		*(*uint32)(pceltFetched) = n
	}
	if n == uint32(celt) {
		return sOk
	}
	return sFalse
}

func enumSkip(this unsafe.Pointer, celt uintptr) uintptr {
	e := (*enumFormatEtcImpl)(this)
	e.index += int(celt)
	if e.index > len(e.formats) {
		e.index = len(e.formats)
		return sFalse
	}
	return sOk
}

func enumReset(this unsafe.Pointer) uintptr {
	e := (*enumFormatEtcImpl)(this)
	e.index = 0
	return sOk
}

func enumClone(this unsafe.Pointer, ppenum unsafe.Pointer) uintptr {
	if ppenum == nil {
		return eInvalidarg
	}
	e := (*enumFormatEtcImpl)(this)
	cl := &enumFormatEtcImpl{
		lpVtbl:  &enumFmtVtbl,
		ref:     1,
		formats: append([]formatEtc(nil), e.formats...),
		index:   e.index,
	}
	liveEnums = append(liveEnums, cl)
	*(*unsafe.Pointer)(ppenum) = unsafe.Pointer(cl)
	return sOk
}

func makeHDrop(paths []string) (uintptr, error) {
	var names []uint16
	for _, p := range paths {
		u, err := syscall.UTF16FromString(p)
		if err != nil {
			return 0, err
		}
		names = append(names, u...)
	}
	names = append(names, 0)

	dfSize := uint32(unsafe.Sizeof(dropFiles{}))
	pathBytes := uint32(len(names) * 2)
	total := uintptr(dfSize + pathBytes)
	gh, _, err := procGlobalAlloc.Call(gmemMoveable|gmemZeroinit, total)
	if gh == 0 {
		return 0, err
	}
	p, _, _ := procGlobalLock.Call(gh)
	if p == 0 {
		procGlobalFree.Call(gh)
		return 0, syscall.ENOMEM
	}
	df := (*dropFiles)(uintptrAsPointer(p))
	df.pFiles = dfSize
	df.fWide = 1
	dst := unsafe.Slice((*byte)(uintptrAsPointer(p+uintptr(dfSize))), pathBytes)
	src := unsafe.Slice((*byte)(unsafe.Pointer(&names[0])), pathBytes)
	copy(dst, src)
	procGlobalUnlock.Call(gh)
	return gh, nil
}

// StartFileDrag inicia un arrastre OLE nativo (CF_HDROP) para que el Explorador acepte la soltada.
func StartFileDrag(paths []string, done func(dropped bool)) {
	if len(paths) == 0 {
		if done != nil {
			done(false)
		}
		return
	}
	if !dragInProgress.CompareAndSwap(false, true) {
		if done != nil {
			done(false)
		}
		return
	}
	go func() {
		defer dragInProgress.Store(false)
		dropped := dragFiles(paths)
		if done != nil {
			done(dropped)
		}
	}()
}

func attachForegroundInput() func() {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return func() {}
	}
	tid, _, _ := procGetWindowThreadProcessId.Call(hwnd, 0)
	our, _, _ := procGetCurrentThreadId.Call()
	if tid == 0 || tid == our {
		return func() {}
	}
	procAttachThreadInput.Call(our, tid, 1)
	return func() {
		procAttachThreadInput.Call(our, tid, 0)
	}
}

func dragFiles(paths []string) bool {
	goruntime.LockOSThread()
	defer goruntime.UnlockOSThread()

	liveEnums = nil
	defer func() { liveEnums = nil }()

	procOleInitialize.Call(0)
	defer procOleUninitialize.Call()
	detach := attachForegroundInput()
	defer detach()

	hdrop, err := makeHDrop(paths)
	if err != nil || hdrop == 0 {
		return false
	}
	dataObj := &iDataObjectImpl{lpVtbl: &dataObjectVtbl, ref: 1, hdrop: hdrop}
	dropSrc := &iDropSourceImpl{lpVtbl: &dropSourceVtbl, ref: 1}

	var effect uint32
	hr, _, _ := procDoDragDrop.Call(
		uintptr(unsafe.Pointer(dataObj)),
		uintptr(unsafe.Pointer(dropSrc)),
		uintptr(dropeffectCopy),
		uintptr(unsafe.Pointer(&effect)),
	)
	dataObjectRelease(unsafe.Pointer(dataObj))
	dropSourceRelease(unsafe.Pointer(dropSrc))
	goruntime.KeepAlive(dataObj)
	goruntime.KeepAlive(dropSrc)
	goruntime.KeepAlive(liveEnums)
	return hr == dragdropSDrop
}
