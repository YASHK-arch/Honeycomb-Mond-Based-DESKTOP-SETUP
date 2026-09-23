package main

import (
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

const (
	WS_OVERLAPPED     = 0x00000000
	WS_CAPTION        = 0x00C00000
	WS_SYSMENU        = 0x00080000
	WS_THICKFRAME     = 0x00040000
	WS_MINIMIZEBOX    = 0x00020000
	WS_VISIBLE        = 0x10000000
	WS_CHILD          = 0x40000000
	WS_TABSTOP        = 0x00010000
	WS_VSCROLL        = 0x00200000
	BS_PUSHBUTTON     = 0x00000000
	ES_LEFT           = 0x0000
	ES_AUTOHSCROLL    = 0x0080
	LBS_NOTIFY        = 0x0001
	LBS_HASSTRINGS    = 0x0040
	SS_LEFT           = 0x00000000
	SS_CENTER         = 0x00000001
	WM_CREATE         = 0x0001
	WM_DESTROY        = 0x0002
	WM_COMMAND        = 0x0111
	WM_PAINT          = 0x000F
	WM_CLOSE          = 0x0010
	WM_SIZE           = 0x0005
	WM_ACTIVATE       = 0x0006
	WM_ERASEBKGND     = 0x0014
	WM_TIMER          = 0x0113
	WM_SETFONT        = 0x0030
	WM_VSCROLL        = 0x0115
	WM_MOUSEWHEEL     = 0x020A
	WM_MOUSEMOVE      = 0x0200
	WM_MOUSELEAVE     = 0x02A3
	WM_MOUSEHOVER     = 0x02A1
	WM_SETCURSOR      = 0x0020
	WM_LBUTTONDOWN    = 0x0201
	WM_USER           = 0x0400
	LB_ADDSTRING      = 0x0180
	LB_RESETCONTENT   = 0x0184
	LB_GETCURSEL      = 0x0188
	LB_SETCURSEL      = 0x0186
	LB_GETCOUNT       = 0x018B
	COLOR_WINDOW      = 5
	COLOR_BTNFACE     = 15
	SW_SHOW           = 5
	SW_HIDE           = 0
	SW_RESTORE        = 9
	MB_OK             = 0x00000000
	MB_ICONERROR      = 0x00000010
	MB_ICONINFO       = 0x00000040
	OFN_EXPLORER      = 0x00080000
	OFN_FILEMUSTEXIST = 0x00001000
	OFN_PATHMUSTEXIST = 0x00000800
	OFN_HIDEREADONLY  = 0x00000004
	EN_CHANGE         = 0x0300

	SB_LINEUP        = 0
	SB_LINEDOWN      = 1
	SB_PAGEUP        = 2
	SB_PAGEDOWN      = 3
	SB_THUMBTRACK    = 5
	SB_THUMBPOSITION = 4

	CREATE_NO_WINDOW = 0x08000000

	WM_ACTION_DONE      = WM_USER + 10
	WM_ACTION_FAILED    = WM_USER + 16
	WM_ITEMS_LOADED     = WM_USER + 11
	WM_APPLY_DONE       = WM_USER + 12
	WM_APPLY_ERR        = WM_USER + 13
	WM_RESET_DONE       = WM_USER + 14
	WM_PICKER_LOADED    = WM_USER + 15
	WM_COLOR_DONE       = WM_USER + 17
	WM_THUMBNAIL_LOADED = WM_USER + 18

	GALLERY_IDLE_TIMER = 901
	GALLERY_IDLE_MS    = 160

	// Custom color picker controls
	COLOR_EDIT_ID   = 401
	COLOR_APPLY_ID  = 402
	COLOR_CANCEL_ID = 403

	// Icon gallery tile dimensions
	TILE_SIZE    = 80
	TILE_PADDING = 6
	TILE_TOTAL   = TILE_SIZE + TILE_PADDING*2 + 18 // 18 for label
	GALLERY_TOP  = 80
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	wic      = syscall.NewLazyDLL("WindowsCodecs.dll")

	procSendMessageW         = user32.NewProc("SendMessageW")
	procPostMessageW         = user32.NewProc("PostMessageW")
	procSetWindowTextW       = user32.NewProc("SetWindowTextW")
	procGetWindowTextLengthW = user32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW       = user32.NewProc("GetWindowTextW")
	procCreateWindowExW      = user32.NewProc("CreateWindowExW")
	procShowWindow           = user32.NewProc("ShowWindow")
	procUpdateWindow         = user32.NewProc("UpdateWindow")
	procEnableWindow         = user32.NewProc("EnableWindow")
	procMessageBoxW          = user32.NewProc("MessageBoxW")
	procGetDlgItem           = user32.NewProc("GetDlgItem")
	procLoadCursorW          = user32.NewProc("LoadCursorW")
	procRegisterClassExW     = user32.NewProc("RegisterClassExW")
	procGetDC                = user32.NewProc("GetDC")
	procReleaseDC            = user32.NewProc("ReleaseDC")
	procDefWindowProcW       = user32.NewProc("DefWindowProcW")
	procDestroyWindow        = user32.NewProc("DestroyWindow")
	procPostQuitMessage      = user32.NewProc("PostQuitMessage")
	procSetForegroundWindow  = user32.NewProc("SetForegroundWindow")
	procInvalidateRect       = user32.NewProc("InvalidateRect")
	procSetTimer             = user32.NewProc("SetTimer")
	procKillTimer            = user32.NewProc("KillTimer")
	procGetClientRect        = user32.NewProc("GetClientRect")
	procFillRect             = user32.NewProc("FillRect")
	procDrawTextW            = user32.NewProc("DrawTextW")
	procSetScrollInfo        = user32.NewProc("SetScrollInfo")
	procGetScrollInfo        = user32.NewProc("GetScrollInfo")
	procBeginPaint           = user32.NewProc("BeginPaint")
	procEndPaint             = user32.NewProc("EndPaint")
	procGetMessageW          = user32.NewProc("GetMessageW")
	procTranslateMessage     = user32.NewProc("TranslateMessage")
	procDispatchMessageW     = user32.NewProc("DispatchMessageW")

	procCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	procDeleteObject           = gdi32.NewProc("DeleteObject")
	procCreateDIBSection       = gdi32.NewProc("CreateDIBSection")
	procGetStockObject         = gdi32.NewProc("GetStockObject")
	procCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	procCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject           = gdi32.NewProc("SelectObject")
	procBitBlt                 = gdi32.NewProc("BitBlt")
	procDeleteDC               = gdi32.NewProc("DeleteDC")
	procSetBkMode              = gdi32.NewProc("SetBkMode")
	procCreatePen              = gdi32.NewProc("CreatePen")
	procRectangle              = gdi32.NewProc("Rectangle")

	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procCoInitialize     = ole32.NewProc("CoInitialize")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")
	procChooseColorW     = comdlg32.NewProc("ChooseColorW")
	procGetOpenFileNameW = comdlg32.NewProc("GetOpenFileNameW")

	rainmeterExe = "C:\\Program Files\\Rainmeter\\Rainmeter.exe"

	hInst         uintptr
	mainWnd       uintptr
	customWnd     uintptr
	iconPickerWnd uintptr

	selectedAction        int
	items                 []DesktopItem
	selectedItem          int
	currentColor          = ""
	currentLogo           = ""
	childProcess          *os.Process
	runningAction         int
	colorPickerBusy       bool
	colorPickerWnd        uintptr
	customizerItemsLoaded bool
	customColorLabel      uintptr

	assetIcons        []string
	filteredIcons     []string
	selectedPickerIdx = -1
	pickerScrollY     int
	pickerClientW     int
	pickerClientH     int

	// WIC factory (initialized once)
	wicFactory uintptr

	// Cached HBITMAPs for the icon gallery. The UI thread owns tileCache;
	// background workers only publish completed thumbnails through thumbnailResults.
	tileCache = map[string]uintptr{}

	thumbnailMu                  sync.Mutex
	thumbnailLoading             = map[thumbnailKey]bool{}
	thumbnailFailed              = map[thumbnailKey]bool{}
	thumbnailResults             = make([]ThumbnailResult, 0, 32)
	pendingAssetList             []string
	pickerGeneration             uint64
	thumbnailActiveGeneration    uint64
	thumbnailPending             = map[thumbnailKey]thumbnailJob{}
	thumbnailCond                = sync.NewCond(&thumbnailMu)
	thumbnailWorkersStarted      bool
	thumbnailNotificationPending bool
	pickerActive                 bool
)

type DesktopItem struct {
	Path string
	Skin string
	Name string
}

type ThumbnailResult struct {
	Generation uint64
	Name       string
	Bitmap     uintptr
}

type thumbnailKey struct {
	Generation uint64
	Name       string
}

type thumbnailJob struct {
	Generation uint64
	Name       string
	HWND       uintptr
}
type Custom struct {
	Color string `json:"color,omitempty"`
	Logo  string `json:"logo,omitempty"`
}

var custom map[string]Custom

func u(s string) *uint16                                                { ptr, _ := syscall.UTF16PtrFromString(s); return ptr }
func call(pr *syscall.LazyProc, a ...uintptr) (uintptr, uintptr, error) { return pr.Call(a...) }
func loword(v uintptr) uint16                                           { return uint16(v & 0xffff) }
func hiword(v uintptr) uint16                                           { return uint16(v >> 16) }

func sendMsg(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := call(procSendMessageW, hwnd, uintptr(msg), w, l)
	return r
}
func postMsg(hwnd uintptr, msg uint32, w, l uintptr) {
	call(procPostMessageW, hwnd, uintptr(msg), w, l)
}

func armGalleryIdleTimer(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	call(procKillTimer, hwnd, GALLERY_IDLE_TIMER)
	call(procSetTimer, hwnd, GALLERY_IDLE_TIMER, GALLERY_IDLE_MS, 0)
}

func cancelGalleryIdleTimer(hwnd uintptr) {
	if hwnd != 0 {
		call(procKillTimer, hwnd, GALLERY_IDLE_TIMER)
	}
}
func setText(hwnd uintptr, s string) {
	call(procSetWindowTextW, hwnd, uintptr(unsafe.Pointer(u(s))))
}
func getText(hwnd uintptr) string {
	n, _, _ := call(procGetWindowTextLengthW, hwnd)
	buf := make([]uint16, n+1)
	call(procGetWindowTextW, hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}
func createWnd(class, title string, style uint32, x, y, w, h int, parent uintptr, id int) uintptr {
	r, _, _ := call(procCreateWindowExW, 0,
		uintptr(unsafe.Pointer(u(class))),
		uintptr(unsafe.Pointer(u(title))),
		uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, uintptr(id), hInst, 0)
	return r
}
func showWnd(hwnd uintptr, cmd int) {
	call(procShowWindow, hwnd, uintptr(cmd))
	call(procUpdateWindow, hwnd)
}
func enableWnd(hwnd uintptr, yes bool) {
	v := uintptr(0)
	if yes {
		v = 1
	}
	call(procEnableWindow, hwnd, v)
}
func msgbox(hwnd uintptr, text, title string, flags uint32) {
	call(procMessageBoxW, hwnd,
		uintptr(unsafe.Pointer(u(text))),
		uintptr(unsafe.Pointer(u(title))),
		uintptr(flags))
}
func findChild(parent uintptr, id int) uintptr {
	r, _, _ := call(procGetDlgItem, parent, uintptr(id))
	return r
}
func label(parent uintptr, text string, x, y, w, h int) uintptr {
	return createWnd("STATIC", text, WS_CHILD|WS_VISIBLE|SS_LEFT, x, y, w, h, parent, 0)
}
func btn(parent uintptr, text string, id, x, y, w, h int) uintptr {
	return createWnd("BUTTON", text, WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON, x, y, w, h, parent, id)
}

// ── Window class registration ──────────────────────────────────────────────────

func regClass(name string, wndproc, bg uintptr) {
	type WNDCLASSEXW struct {
		Size, Style uint32
		WndProc     uintptr
		ClsExtra    int32
		WndExtra    int32
		Instance    uintptr
		Icon        uintptr
		Cursor      uintptr
		Background  uintptr
		MenuName    *uint16
		ClassName   *uint16
		IconSm      uintptr
	}
	wc := WNDCLASSEXW{
		Size:       uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		Style:      0x0003,
		WndProc:    wndproc,
		Instance:   hInst,
		Cursor:     32512, // IDC_ARROW pre-loaded value from LoadCursor(nil, IDC_ARROW)
		Background: bg,
		ClassName:  u(name),
	}
	// LoadCursor properly
	cur, _, _ := call(procLoadCursorW, 0, 32512)
	wc.Cursor = cur
	call(procRegisterClassExW, uintptr(unsafe.Pointer(&wc)))
}

// ── WIC PNG loading ────────────────────────────────────────────────────────────

// initWIC creates the WIC imaging factory (COM).
func initWIC() {
	// CoInitialize
	call(procCoInitialize, 0)
	// CLSID_WICImagingFactory = {CACAF262-9370-4615-A13B-9F5539DA4C0A}
	clsid := [16]byte{0x62, 0xF2, 0xCA, 0xCA, 0x70, 0x93, 0x15, 0x46, 0xA1, 0x3B, 0x9F, 0x55, 0x39, 0xDA, 0x4C, 0x0A}
	// IID_IWICImagingFactory  = {EC5EC8A9-C395-4314-9C77-54D7A935FF70}
	iid := [16]byte{0xA9, 0xC8, 0x5E, 0xEC, 0x95, 0xC3, 0x14, 0x43, 0x9C, 0x77, 0x54, 0xD7, 0xA9, 0x35, 0xFF, 0x70}
	call(procCoCreateInstance,
		uintptr(unsafe.Pointer(&clsid)),
		0, 1, // CLSCTX_INPROC_SERVER
		uintptr(unsafe.Pointer(&iid)),
		uintptr(unsafe.Pointer(&wicFactory)))
}

// loadPNGasBitmap loads a PNG file via WIC and returns an HBITMAP (32bpp BGRA).
// Returns 0 on failure.
func loadPNGasBitmap(path string, tileW, tileH int) uintptr {
	if wicFactory == 0 {
		return 0
	}

	// WIC vtable offsets (IWICImagingFactory COM interface)
	// CreateDecoderFromFilename is vtable slot 3
	vtbl := *(*[256]uintptr)(unsafe.Pointer(wicFactory))
	_ = vtbl

	// Easier: use WICConvertBitmapSource pattern through raw vtable calls.
	// vtable[0]=QueryInterface, [1]=AddRef, [2]=Release,
	// [3]=CreateDecoderFromFilename, ...
	var decoder uintptr
	pathW, _ := syscall.UTF16PtrFromString(path)
	// IWICImagingFactory::CreateDecoderFromFilename (vtable slot 3)
	factory := *(**[256]uintptr)(unsafe.Pointer(&wicFactory))
	r, _, _ := syscall.SyscallN(factory[3],
		wicFactory,
		uintptr(unsafe.Pointer(pathW)),
		0, 0x20, // GENERIC_READ = 0x80000000, but WIC uses 0x20 for metadata
		uintptr(unsafe.Pointer(&decoder)))
	if r != 0 || decoder == 0 {
		return 0
	}
	defer func() {
		dec := *(**[256]uintptr)(unsafe.Pointer(&decoder))
		syscall.SyscallN(dec[2], decoder) // Release
	}()

	// IWICBitmapDecoder::GetFrame(0, &frame)
	var frame uintptr
	decVtbl := *(**[256]uintptr)(unsafe.Pointer(&decoder))
	r, _, _ = syscall.SyscallN(decVtbl[9], decoder, 0, uintptr(unsafe.Pointer(&frame)))
	if r != 0 || frame == 0 {
		return 0
	}
	defer func() {
		fv := *(**[256]uintptr)(unsafe.Pointer(&frame))
		syscall.SyscallN(fv[2], frame)
	}()

	// IWICBitmapSource::GetSize
	frameVtbl := *(**[256]uintptr)(unsafe.Pointer(&frame))
	var imgW, imgH uint32
	syscall.SyscallN(frameVtbl[3], frame,
		uintptr(unsafe.Pointer(&imgW)),
		uintptr(unsafe.Pointer(&imgH)))

	if imgW == 0 || imgH == 0 {
		return 0
	}

	// Scale to tile size via WIC scaler (vtable slot 17 on factory = CreateBitmapScaler)
	var scaler uintptr
	syscall.SyscallN(factory[17], wicFactory, uintptr(unsafe.Pointer(&scaler)))
	if scaler == 0 {
		return 0
	}
	defer func() {
		sv := *(**[256]uintptr)(unsafe.Pointer(&scaler))
		syscall.SyscallN(sv[2], scaler)
	}()
	sv := *(**[256]uintptr)(unsafe.Pointer(&scaler))
	// IWICBitmapScaler::Initialize(source, dstW, dstH, WICBitmapInterpolationModeHighQualityCubic=4)
	r, _, _ = syscall.SyscallN(sv[3], scaler, frame,
		uintptr(tileW), uintptr(tileH), 4)
	if r != 0 {
		return 0
	}

	// Convert to 32bpp BGRA via IWICFormatConverter (factory vtable slot 18)
	var conv uintptr
	syscall.SyscallN(factory[18], wicFactory, uintptr(unsafe.Pointer(&conv)))
	if conv == 0 {
		return 0
	}
	defer func() {
		cv := *(**[256]uintptr)(unsafe.Pointer(&conv))
		syscall.SyscallN(cv[2], conv)
	}()
	cv := *(**[256]uintptr)(unsafe.Pointer(&conv))
	// GUID_WICPixelFormat32bppBGRA
	fmtBGRA := [16]byte{0x3C, 0xA4, 0xB8, 0x6E, 0x55, 0x1B, 0xD3, 0x11, 0x9C, 0x57, 0x00, 0x00, 0xF8, 0x1F, 0x14, 0x00}
	r, _, _ = syscall.SyscallN(cv[3], conv,
		scaler,
		uintptr(unsafe.Pointer(&fmtBGRA)),
		0, 0, 0, 0) // no palette
	if r != 0 {
		return 0
	}

	// Create DIB section
	type BITMAPINFOHEADER struct {
		Size          uint32
		Width         int32
		Height        int32
		Planes        uint16
		BitCount      uint16
		Compression   uint32
		SizeImage     uint32
		XPelsPerMeter int32
		YPelsPerMeter int32
		ClrUsed       uint32
		ClrImportant  uint32
	}
	bih := BITMAPINFOHEADER{
		Size:     uint32(unsafe.Sizeof(BITMAPINFOHEADER{})),
		Width:    int32(tileW),
		Height:   -int32(tileH), // negative = top-down
		Planes:   1,
		BitCount: 32,
	}
	var bits uintptr
	hdc, _, _ := call(procGetDC, 0)
	hbm, _, _ := call(procCreateDIBSection,
		hdc,
		uintptr(unsafe.Pointer(&bih)),
		0, // DIB_RGB_COLORS
		uintptr(unsafe.Pointer(&bits)),
		0, 0)
	call(procReleaseDC, 0, hdc)
	if hbm == 0 || bits == 0 {
		return 0
	}

	// Copy pixels: IWICBitmapSource::CopyPixels (slot 6 on converter)
	stride := uint32(tileW * 4)
	bufSize := stride * uint32(tileH)
	r, _, _ = syscall.SyscallN(cv[6], conv,
		0, // no clip rect
		uintptr(stride),
		uintptr(bufSize),
		bits)
	if r != 0 {
		call(procDeleteObject, hbm)
		return 0
	}
	return hbm
}

// loadAssetThumbnail decodes and scales an asset on a worker goroutine, then
// creates a small top-down 32bpp BGRA DIB section. WM_PAINT never performs
// filesystem access or image decoding.
func loadAssetThumbnail(path string, tileW, tileH int) uintptr {
	f, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return 0
	}
	bounds := src.Bounds()
	sw, sh := bounds.Dx(), bounds.Dy()
	if sw <= 0 || sh <= 0 || tileW <= 0 || tileH <= 0 {
		return 0
	}

	// Fit while preserving aspect ratio and center within the thumbnail.
	dw, dh := tileW, tileH
	if sw*dh > sh*dw {
		dh = sh * dw / sw
	} else {
		dw = sw * dh / sh
	}
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	offX := (tileW - dw) / 2
	offY := (tileH - dh) / 2

	type BITMAPINFOHEADER struct {
		Size          uint32
		Width         int32
		Height        int32
		Planes        uint16
		BitCount      uint16
		Compression   uint32
		SizeImage     uint32
		XPelsPerMeter int32
		YPelsPerMeter int32
		ClrUsed       uint32
		ClrImportant  uint32
	}
	bih := BITMAPINFOHEADER{
		Size:     uint32(unsafe.Sizeof(BITMAPINFOHEADER{})),
		Width:    int32(tileW),
		Height:   -int32(tileH),
		Planes:   1,
		BitCount: 32,
	}

	var bits uintptr
	hdc, _, _ := call(procGetDC, 0)
	hbm, _, _ := call(procCreateDIBSection,
		hdc,
		uintptr(unsafe.Pointer(&bih)),
		0,
		uintptr(unsafe.Pointer(&bits)),
		0, 0)
	call(procReleaseDC, 0, hdc)
	if hbm == 0 || bits == 0 {
		return 0
	}

	pixels := unsafe.Slice((*byte)(unsafe.Pointer(bits)), tileW*tileH*4)
	for i := range pixels {
		pixels[i] = 0
	}

	for y := 0; y < dh; y++ {
		sy := bounds.Min.Y + y*sh/dh
		for x := 0; x < dw; x++ {
			sx := bounds.Min.X + x*sw/dw
			r, g, b, a := src.At(sx, sy).RGBA()
			dx := offX + x
			dy := offY + y
			idx := (dy*tileW + dx) * 4
			pixels[idx+0] = uint8(b >> 8)
			pixels[idx+1] = uint8(g >> 8)
			pixels[idx+2] = uint8(r >> 8)
			pixels[idx+3] = uint8(a >> 8)
		}
	}
	return hbm
}

func startThumbnailWorkers() {
	thumbnailMu.Lock()
	if thumbnailWorkersStarted {
		thumbnailMu.Unlock()
		return
	}
	thumbnailWorkersStarted = true
	thumbnailMu.Unlock()

	// Thumbnail decoding is deliberately bounded. The scheduler below keeps only
	// work for the current visible viewport, so fast scrolling cannot build an
	// ever-growing backlog of obsolete image jobs.
	for i := 0; i < 1; i++ {
		go thumbnailWorker()
	}
}

func thumbnailWorker() {
	for {
		thumbnailMu.Lock()
		for len(thumbnailPending) == 0 {
			thumbnailCond.Wait()
		}

		// Pick one pending job. Obsolete jobs from an older picker generation are
		// removed without touching the filesystem.
		var job thumbnailJob
		found := false
		for key, candidate := range thumbnailPending {
			if key.Generation != thumbnailActiveGeneration {
				delete(thumbnailPending, key)
				delete(thumbnailLoading, key)
				continue
			}
			job = candidate
			delete(thumbnailPending, key)
			found = true
			break
		}
		thumbnailMu.Unlock()

		if !found {
			continue
		}

		hbm := loadAssetThumbnail(filepath.Join(assetsDir(), job.Name), TILE_SIZE, TILE_SIZE)

		thumbnailMu.Lock()
		key := thumbnailKey{Generation: job.Generation, Name: job.Name}
		delete(thumbnailLoading, key)

		stale := job.Generation != thumbnailActiveGeneration || job.Generation != pickerGeneration || iconPickerWnd == 0
		post := false
		if hbm != 0 && !stale {
			thumbnailResults = append(thumbnailResults, ThumbnailResult{
				Generation: job.Generation,
				Name:       job.Name,
				Bitmap:     hbm,
			})
			if !thumbnailNotificationPending {
				thumbnailNotificationPending = true
				post = true
			}
		} else if hbm == 0 && !stale {
			thumbnailFailed[key] = true
		}
		thumbnailMu.Unlock()

		if hbm != 0 && (stale || !post && job.Generation != thumbnailActiveGeneration) {
			call(procDeleteObject, hbm)
		}
		if post {
			if r, _, _ := call(procPostMessageW, job.HWND, uintptr(WM_THUMBNAIL_LOADED), 0, 0); r == 0 {
				thumbnailMu.Lock()
				for i := range thumbnailResults {
					if thumbnailResults[i].Generation == job.Generation &&
						thumbnailResults[i].Name == job.Name &&
						thumbnailResults[i].Bitmap == hbm {
						thumbnailResults = append(thumbnailResults[:i], thumbnailResults[i+1:]...)
						break
					}
				}
				thumbnailNotificationPending = false
				thumbnailMu.Unlock()
				call(procDeleteObject, hbm)
			}
		}
	}
}

// scheduleVisibleThumbnails is called only on the picker UI thread. It queues
// thumbnails for the current viewport (with one row of look-ahead) and drops
// queued work that is no longer relevant. WM_PAINT itself never performs I/O,
// decodes images, or submits work.
func scheduleVisibleThumbnails(hwnd uintptr) {
	if hwnd == 0 || len(filteredIcons) == 0 || !pickerActive {
		return
	}
	startThumbnailWorkers()

	cols := tilesPerRow()
	if cols < 1 {
		cols = 1
	}
	viewportTop := pickerScrollY - TILE_TOTAL
	if viewportTop < 0 {
		viewportTop = 0
	}
	viewportBottom := pickerScrollY + (pickerClientH - GALLERY_TOP) + TILE_TOTAL
	if viewportBottom < 0 {
		viewportBottom = 0
	}
	firstRow := viewportTop / TILE_TOTAL
	lastRow := viewportBottom / TILE_TOTAL
	if lastRow < firstRow {
		lastRow = firstRow
	}
	start := firstRow * cols
	end := (lastRow + 1) * cols
	if start < 0 {
		start = 0
	}
	if end > len(filteredIcons) {
		end = len(filteredIcons)
	}
	if start >= end {
		return
	}

	thumbnailMu.Lock()
	thumbnailActiveGeneration = pickerGeneration

	// Remove queued jobs that are outside the current viewport or belong to an
	// older search/scroll generation. This is what prevents rapid scrolling from
	// creating a large backlog that continues decoding after the user has moved on.
	wanted := make(map[thumbnailKey]bool, end-start)
	for i := start; i < end; i++ {
		wanted[thumbnailKey{Generation: pickerGeneration, Name: filteredIcons[i]}] = true
	}
	for key := range thumbnailPending {
		if key.Generation != pickerGeneration || !wanted[key] {
			delete(thumbnailPending, key)
			delete(thumbnailLoading, key)
		}
	}

	for i := start; i < end; i++ {
		name := filteredIcons[i]
		key := thumbnailKey{Generation: pickerGeneration, Name: name}
		if _, ok := tileCache[name]; ok {
			continue
		}
		if thumbnailLoading[key] || thumbnailFailed[key] {
			continue
		}
		thumbnailLoading[key] = true
		thumbnailPending[key] = thumbnailJob{Generation: pickerGeneration, Name: name, HWND: hwnd}
	}
	thumbnailCond.Broadcast()
	thumbnailMu.Unlock()
}

func consumeThumbnailResults(generation uint64) []ThumbnailResult {
	thumbnailMu.Lock()
	defer thumbnailMu.Unlock()
	thumbnailNotificationPending = false
	out := make([]ThumbnailResult, 0, len(thumbnailResults))
	keep := thumbnailResults[:0]
	for _, r := range thumbnailResults {
		if r.Generation == generation {
			out = append(out, r)
		} else if r.Bitmap != 0 {
			call(procDeleteObject, r.Bitmap)
		}
	}
	thumbnailResults = keep
	return out
}

func discardThumbnailResults(generation uint64) {
	thumbnailMu.Lock()
	defer thumbnailMu.Unlock()
	keep := thumbnailResults[:0]
	for _, r := range thumbnailResults {
		if r.Generation == generation {
			if r.Bitmap != 0 {
				call(procDeleteObject, r.Bitmap)
			}
		} else {
			keep = append(keep, r)
		}
	}
	thumbnailResults = keep
}

// ── main ───────────────────────────────────────────────────────────────────────

func main() {
	hInst, _, _ = call(procGetModuleHandleW, 0)
	initWIC()
	custom = loadCustom()

	// Stock brushes for backgrounds
	btnFaceBrush, _, _ := call(procGetStockObject, 0) // WHITE_BRUSH = 0
	_ = btnFaceBrush
	defBg := uintptr(COLOR_BTNFACE + 1)

	regClass("HoneycombCC", syscall.NewCallback(mainProc), defBg)
	regClass("HoneycombCust", syscall.NewCallback(customProc), defBg)
	regClass("HoneycombPicker", syscall.NewCallback(pickerProc), uintptr(COLOR_WINDOW+1))
	regClass("HoneycombColorPicker", syscall.NewCallback(colorPickerProc), defBg)

	mainWnd = createWnd("HoneycombCC", "Honeycomb Control Center",
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX,
		200, 120, 560, 470, 0, 0)
	if mainWnd == 0 {
		msgbox(0, "CreateWindow failed for main window.", "Honeycomb Error", MB_OK|MB_ICONERROR)
		return
	}
	buildMain(mainWnd)
	call(procShowWindow, mainWnd, SW_SHOW)
	call(procUpdateWindow, mainWnd)

	// Message loop
	type MSG struct {
		hwnd    uintptr
		message uint32
		wParam  uintptr
		lParam  uintptr
		time    uint32
		ptX     int32
		ptY     int32
	}
	var msg MSG
	for {
		r, _, _ := call(procGetMessageW, uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		call(procTranslateMessage, uintptr(unsafe.Pointer(&msg)))
		call(procDispatchMessageW, uintptr(unsafe.Pointer(&msg)))
	}
}

// ── Main window ────────────────────────────────────────────────────────────────

func buildMain(w uintptr) {
	label(w, "◈  HONEYCOMB", 32, 25, 450, 35)
	label(w, "Desktop Controller", 32, 62, 450, 25)
	btn(w, "Honeycomb Desktop", 101, 32, 105, 490, 58)
	btn(w, "Windows Desktop", 102, 32, 175, 490, 58)
	btn(w, "Customize Desktop", 103, 32, 245, 490, 58)
	btn(w, "Confirm", 104, 145, 325, 125, 45)
	btn(w, "Cancel", 105, 290, 325, 125, 45)
	label(w, "Select an action, then press Confirm.", 32, 390, 490, 30)
}

func mainProc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case WM_COMMAND:
		id := int(loword(w))
		if code := int(uint16(w >> 16)); code == 0 || code == 1 {
			switch id {
			case 101:
				if runningAction != 0 {
					return 0
				}
				selectedAction = 1
				setText(findChild(hwnd, 104), "Confirm: Honeycomb ON")
			case 102:
				if runningAction != 0 && runningAction != 1 {
					return 0
				}
				selectedAction = 2
				setText(findChild(hwnd, 104), "Confirm: Windows Desktop")
			case 103:
				if runningAction != 0 {
					return 0
				}
				openCustomizer()
			case 104:
				if runningAction == 0 && selectedAction != 0 {
					launchAction(hwnd, selectedAction)
				}
			case 105:
				if runningAction != 0 {
					return 0
				}
				selectedAction = 0
				setText(findChild(hwnd, 104), "Confirm")
			}
		}
		return 0
	case WM_ACTION_DONE:
		selectedAction = 0
		childProcess = nil
		runningAction = 0
		setMainActionBusy(0)
		return 0
	case WM_ACTION_FAILED:
		selectedAction = 0
		childProcess = nil
		runningAction = 0
		setMainActionBusy(0)
		msgbox(hwnd, "Could not start the Honeycomb PowerShell controller.", "Honeycomb", MB_OK|MB_ICONERROR)
		return 0
	case WM_CLOSE:
		call(procDestroyWindow, hwnd)
		return 0
	case WM_DESTROY:
		call(procPostQuitMessage, 0)
		return 0
	}
	r, _, _ := call(procDefWindowProcW, hwnd, uintptr(msg), w, l)
	return r
}

func setMainActionBusy(running int) {
	// While an ON/OFF script is running, prevent accidental duplicate calls.
	// The opposite mode remains available so a long-running ON watcher can be stopped.
	ids := []int{101, 102, 103, 104, 105}
	for _, id := range ids {
		h := findChild(mainWnd, id)
		if h != 0 {
			enableWnd(h, false)
		}
	}
	if running == 1 {
		// ON is long-running; allow only Windows Desktop (OFF) as the escape action.
		enableWnd(findChild(mainWnd, 102), true)
		setText(findChild(mainWnd, 104), "Honeycomb ON is running…")
	} else if running == 2 {
		setText(findChild(mainWnd, 104), "Windows Desktop is switching…")
	} else {
		for _, id := range ids {
			h := findChild(mainWnd, id)
			if h != 0 {
				enableWnd(h, true)
			}
		}
		setText(findChild(mainWnd, 104), "Confirm")
	}
}

func launchAction(hwnd uintptr, action int) {
	if runningAction != 0 {
		return
	}
	script := "Honeycomb-Desktop-OFF.ps1"
	if action == 1 {
		script = "Honeycomb-Desktop-ON.ps1"
	}
	path := filepath.Join(rainmeterRoot(), "scripts", script)
	if _, e := os.Stat(path); e != nil {
		msgbox(hwnd, "Could not find:\n"+path, "Honeycomb", MB_OK|MB_ICONERROR)
		return
	}

	// The UI thread does ONLY state changes here. Process creation itself is
	// deliberately moved to a worker goroutine: Windows can occasionally
	// stall CreateProcess/PowerShell startup while Defender, Explorer, or
	// PowerShell initialization is doing work. That must never freeze the UI.
	runningAction = action
	setMainActionBusy(action)

	go func(act int, scriptPath string) {
		cmd := exec.Command("powershell.exe",
			"-NoProfile",
			"-ExecutionPolicy", "Bypass",
			"-WindowStyle", "Hidden",
			"-File", scriptPath)
		cmd.Dir = filepath.Dir(scriptPath)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0}

		// The GUI controller has no console. Do not inherit/attach stdout or
		// stderr from it; the PowerShell watcher can emit progress continuously
		// and inherited handles can cause process I/O to stall unexpectedly.
		devNull, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		if err == nil {
			cmd.Stdout = devNull
			cmd.Stderr = devNull
			defer devNull.Close()
		}

		if err := cmd.Start(); err != nil {
			postMsg(mainWnd, WM_ACTION_FAILED, 0, 0)
			return
		}

		// No UI access from this goroutine. Completion is marshalled back to
		// the main message loop.
		_ = cmd.Wait()
		postMsg(mainWnd, WM_ACTION_DONE, uintptr(act), 0)
	}(action, path)
}

// ── Customizer window ──────────────────────────────────────────────────────────

func openCustomizer() {
	if customWnd != 0 {
		showWnd(customWnd, SW_RESTORE)
		return
	}
	customWnd = createWnd("HoneycombCust", "Honeycomb Customizer",
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX|WS_THICKFRAME,
		230, 100, 760, 560, 0, 0)
	buildCustomizer(customWnd)
	showWnd(customWnd, SW_SHOW)
}

func buildCustomizer(w uintptr) {
	label(w, "Customize Desktop Item", 28, 20, 600, 30)
	createWnd("LISTBOX", "", WS_CHILD|WS_VISIBLE|WS_TABSTOP|LBS_NOTIFY|LBS_HASSTRINGS|WS_VSCROLL,
		28, 90, 320, 380, w, 201)
	label(w, "Selected item", 380, 90, 300, 24)
	customColorLabel = label(w, "Hex color: Default", 380, 125, 280, 24)
	btn(w, "Choose Color", 202, 500, 145, 200, 45)
	btn(w, "Browse Icon Library", 203, 380, 200, 155, 45)
	btn(w, "Upload Your Own", 207, 545, 200, 155, 45)
	label(w, "Logo: Windows icon", 380, 255, 300, 24)
	btn(w, "Apply", 204, 380, 440, 150, 45)
	btn(w, "Reset", 205, 545, 440, 150, 45)
	label(w, "Changes apply only to the selected Honeycomb tile.", 28, 500, 680, 30)
	// Load the desktop list exactly once when the Customizer opens.
	// No button, color change, selection, or repaint re-fetches items.
	customizerItemsLoaded = false
	go func(target uintptr) {
		loadItems()
		postMsg(target, WM_ITEMS_LOADED, 0, 0)
	}(w)
}

func customProc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case WM_COLOR_DONE:
		colorPickerBusy = false
		if colorPickerWnd != 0 {
			call(procDestroyWindow, colorPickerWnd)
		}
		enableWnd(findChild(hwnd, 202), true)
		if l != 0 {
			rgb := uint32(w)
			currentColor = fmt.Sprintf("#%02X%02X%02X", rgb&255, (rgb>>8)&255, (rgb>>16)&255)
			updateCustomizerColorLabel(hwnd)
		}
		return 0
	case WM_ITEMS_LOADED:
		list := findChild(hwnd, 201)
		sendMsg(list, LB_RESETCONTENT, 0, 0)
		for _, it := range items {
			sendMsg(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(u(it.Name))))
		}
		customizerItemsLoaded = true
		if len(items) > 0 {
			sendMsg(list, LB_SETCURSEL, 0, 0)
			selectedItem = 0
			loadSelectedCustom(hwnd)
		}
	case WM_APPLY_DONE:
		enableWnd(findChild(hwnd, 204), true)
		enableWnd(findChild(hwnd, 205), true)
		setText(hwnd, "Honeycomb Customizer")
		msgbox(hwnd, "Customization applied!", "Honeycomb", MB_OK|MB_ICONINFO)
	case WM_APPLY_ERR:
		enableWnd(findChild(hwnd, 204), true)
		enableWnd(findChild(hwnd, 205), true)
		setText(hwnd, "Honeycomb Customizer")
		msgbox(hwnd, "Apply failed — check that the skin INI exists.", "Honeycomb", MB_OK|MB_ICONERROR)
	case WM_RESET_DONE:
		enableWnd(findChild(hwnd, 204), true)
		enableWnd(findChild(hwnd, 205), true)
		setText(hwnd, "Honeycomb Customizer")
		msgbox(hwnd, "Customization reset.", "Honeycomb", MB_OK|MB_ICONINFO)
	case WM_COMMAND:
		id := int(loword(w))
		code := int(uint16(w >> 16))
		switch id {
		case 201:
			if code == 1 {
				sel := int(sendMsg(findChild(hwnd, 201), LB_GETCURSEL, 0, 0))
				if sel >= 0 && sel < len(items) {
					selectedItem = sel
					loadSelectedCustom(hwnd)
				}
			}
		case 202:
			if !colorPickerBusy {
				colorPickerBusy = true
				enableWnd(findChild(hwnd, 202), false)
				openColorPicker(hwnd)
			}
		case 203:
			openIconPicker(hwnd)
		case 207:
			uploadLogo(hwnd)
		case 204:
			applyCustomizationAsync(hwnd)
		case 205:
			resetCustomizationAsync(hwnd)
		}
		return 0
	case WM_CLOSE:
		call(procDestroyWindow, hwnd)
		return 0
	case WM_DESTROY:
		customWnd = 0
		return 0
	}
	r, _, _ := call(procDefWindowProcW, hwnd, uintptr(msg), w, l)
	return r
}

// ── Icon Picker Window ─────────────────────────────────────────────────────────

func openIconPicker(parent uintptr) {
	if iconPickerWnd != 0 {
		showWnd(iconPickerWnd, SW_RESTORE)
		call(procSetForegroundWindow, iconPickerWnd)
		return
	}
	pickerScrollY = 0
	selectedPickerIdx = -1
	pickerClientW = 0
	pickerClientH = 0
	pickerActive = true
	pickerGeneration++
	generation := pickerGeneration

	thumbnailMu.Lock()
	thumbnailActiveGeneration = generation
	thumbnailNotificationPending = false
	thumbnailCond.Broadcast()
	thumbnailMu.Unlock()

	for k, hbm := range tileCache {
		if hbm != 0 {
			call(procDeleteObject, hbm)
		}
		delete(tileCache, k)
	}

	iconPickerWnd = createWnd("HoneycombPicker", "Icon Library — Honeycomb",
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX|WS_THICKFRAME|WS_VSCROLL,
		100, 60, 960, 680, parent, 0)
	if iconPickerWnd == 0 {
		msgbox(parent, "Failed to create icon picker window.", "Honeycomb", MB_OK|MB_ICONERROR)
		return
	}
	createWnd("EDIT", "", WS_CHILD|WS_VISIBLE|WS_TABSTOP|ES_LEFT|ES_AUTOHSCROLL,
		10, 10, 790, 28, iconPickerWnd, 301)
	btn(iconPickerWnd, "Select", 302, 810, 10, 100, 28)
	label(iconPickerWnd, "Click an icon, then press Select", 10, 46, 820, 22)
	showWnd(iconPickerWnd, SW_SHOW)

	// Directory enumeration runs in the background. The gallery is immediately
	// usable; thumbnails are loaded lazily in separate workers.
	go func(target uintptr, gen uint64) {
		names := scanAssets()
		thumbnailMu.Lock()
		pendingAssetList = names
		thumbnailMu.Unlock()
		postMsg(target, WM_PICKER_LOADED, 0, 0)
	}(iconPickerWnd, generation)
}

func scanAssets() []string {
	entries, err := os.ReadDir(assetsDir())
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".png" || ext == ".jpg" || ext == ".jpeg" {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

func loadAssets() {
	names := scanAssets()
	thumbnailMu.Lock()
	pendingAssetList = names
	thumbnailMu.Unlock()
}

func filterAssets(query string) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		filteredIcons = assetIcons
		return
	}
	var out []string
	for _, n := range assetIcons {
		if strings.Contains(strings.ToLower(n), query) {
			out = append(out, n)
		}
	}
	filteredIcons = out
}

func tilesPerRow() int {
	if pickerClientW < 1 {
		return 8
	}
	cols := pickerClientW / (TILE_TOTAL)
	if cols < 1 {
		cols = 1
	}
	return cols
}

func totalScrollHeight() int {
	cols := tilesPerRow()
	rows := (len(filteredIcons) + cols - 1) / cols
	return rows * TILE_TOTAL
}

func updateVScroll(hwnd uintptr) {
	type SCROLLINFO struct {
		cbSize uint32
		fMask  uint32
		nMin   int32
		nMax   int32
		nPage  uint32
		nPos   int32
		nTrack int32
	}
	visH := pickerClientH - GALLERY_TOP
	if visH < 0 {
		visH = 0
	}
	si := SCROLLINFO{
		cbSize: uint32(unsafe.Sizeof(SCROLLINFO{})),
		fMask:  0x17, // SIF_ALL
		nMin:   0,
		nMax:   int32(totalScrollHeight()),
		nPage:  uint32(visH),
		nPos:   int32(pickerScrollY),
	}
	call(procSetScrollInfo, hwnd, 1, uintptr(unsafe.Pointer(&si)), 1)
}

func clampScrollY(hwnd uintptr) {
	visH := pickerClientH - GALLERY_TOP
	maxY := totalScrollHeight() - visH
	if maxY < 0 {
		maxY = 0
	}
	if pickerScrollY < 0 {
		pickerScrollY = 0
	}
	if pickerScrollY > maxY {
		pickerScrollY = maxY
	}
	updateVScroll(hwnd)
}

func pickerProc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case WM_PICKER_LOADED:
		thumbnailMu.Lock()
		names := append([]string(nil), pendingAssetList...)
		pendingAssetList = nil
		thumbnailMu.Unlock()
		assetIcons = names
		filteredIcons = append([]string(nil), names...)
		selectedPickerIdx = -1
		pickerScrollY = 0
		clampScrollY(hwnd)
		// Do not decode thumbnails during the first paint. Give the UI a quiet
		// frame first, then start lazy decoding after the gallery has settled.
		armGalleryIdleTimer(hwnd)
		call(procInvalidateRect, hwnd, 0, 1)

	case WM_THUMBNAIL_LOADED:
		results := consumeThumbnailResults(pickerGeneration)
		for _, r := range results {
			if old, ok := tileCache[r.Name]; ok && old != 0 {
				call(procDeleteObject, old)
			}
			tileCache[r.Name] = r.Bitmap
		}
		call(procInvalidateRect, hwnd, 0, 0)

	case WM_SIZE:
		pickerClientW = int(l & 0xFFFF)
		pickerClientH = int(l >> 16)
		clampScrollY(hwnd)
		armGalleryIdleTimer(hwnd)
		call(procInvalidateRect, hwnd, 0, 1)

	case WM_VSCROLL:
		action := int(loword(w))
		type SCROLLINFO struct {
			cbSize     uint32
			fMask      uint32
			nMin, nMax int32
			nPage      uint32
			nPos       int32
			nTrack     int32
		}
		si := SCROLLINFO{cbSize: uint32(unsafe.Sizeof(SCROLLINFO{})), fMask: 0x17}
		call(procGetScrollInfo, hwnd, 1, uintptr(unsafe.Pointer(&si)))
		switch action {
		case SB_LINEUP:
			pickerScrollY -= TILE_TOTAL / 2
		case SB_LINEDOWN:
			pickerScrollY += TILE_TOTAL / 2
		case SB_PAGEUP:
			pickerScrollY -= pickerClientH - GALLERY_TOP
		case SB_PAGEDOWN:
			pickerScrollY += pickerClientH - GALLERY_TOP
		case SB_THUMBTRACK, SB_THUMBPOSITION:
			pickerScrollY = int(si.nTrack)
		}
		clampScrollY(hwnd)
		// Fast scrolling must stay paint-only. Thumbnail work starts only after
		// the mouse has been idle for a short period.
		armGalleryIdleTimer(hwnd)
		call(procInvalidateRect, hwnd, 0, 1)

	case WM_MOUSEWHEEL:
		delta := int(int16(hiword(w)))
		if delta > 0 {
			pickerScrollY -= TILE_TOTAL
		} else {
			pickerScrollY += TILE_TOTAL
		}
		clampScrollY(hwnd)
		armGalleryIdleTimer(hwnd)
		call(procInvalidateRect, hwnd, 0, 1)

	case WM_TIMER:
		if w == GALLERY_IDLE_TIMER {
			cancelGalleryIdleTimer(hwnd)
			scheduleVisibleThumbnails(hwnd)
		}
		return 0

	case WM_ACTIVATE:
		// When the user rapidly switches windows, stop queuing new thumbnail
		// work. Any single decode already in progress is allowed to finish, but
		// the gallery will not accumulate background work while inactive.
		pickerActive = loword(w) != 0
		if pickerActive {
			armGalleryIdleTimer(hwnd)
		} else {
			cancelGalleryIdleTimer(hwnd)
			thumbnailMu.Lock()
			for k := range thumbnailPending {
				delete(thumbnailPending, k)
				delete(thumbnailLoading, k)
			}
			thumbnailCond.Broadcast()
			thumbnailMu.Unlock()
		}
		return 0

	// There is intentionally no hover / mouse-tracking logic in the Control
	// Center. Mouse movement over the gallery never triggers rendering, rescans,
	// animations, or thumbnail loads.
	case WM_MOUSEMOVE, WM_MOUSELEAVE, WM_MOUSEHOVER:
		return 0

	case WM_LBUTTONDOWN:
		cx := int(int16(l & 0xFFFF))
		cy := int(int16(l>>16)) + pickerScrollY - GALLERY_TOP
		if cy < 0 {
			return 0
		}
		cols := tilesPerRow()
		col := cx / TILE_TOTAL
		row := cy / TILE_TOTAL
		if col < 0 || col >= cols {
			return 0
		}
		idx := row*cols + col
		if idx >= 0 && idx < len(filteredIcons) {
			selectedPickerIdx = idx
			call(procInvalidateRect, hwnd, 0, 1)
		}

	case WM_COMMAND:
		id := int(loword(w))
		code := int(uint16(w >> 16))
		if id == 301 && code == EN_CHANGE {
			q := getText(findChild(hwnd, 301))
			filterAssets(q)
			selectedPickerIdx = -1
			pickerScrollY = 0
			// Search only changes the in-memory list. Keep decoded thumbnails so
			// moving between searches does not trigger image reloads.
			clampScrollY(hwnd)
			armGalleryIdleTimer(hwnd)
			call(procInvalidateRect, hwnd, 0, 1)
		} else if id == 302 {
			if selectedPickerIdx >= 0 && selectedPickerIdx < len(filteredIcons) {
				applyPickerSelection(hwnd)
			} else {
				msgbox(hwnd, "Please click an icon tile first.", "No Selection", MB_OK|MB_ICONINFO)
			}
		}
		return 0

	case WM_PAINT:
		drawGallery(hwnd)
		return 0

	case WM_ERASEBKGND:
		return 1

	case WM_CLOSE:
		cancelGalleryIdleTimer(hwnd)
		pickerActive = false
		// Invalidate workers from this picker session before destroying the window.
		discardThumbnailResults(pickerGeneration)
		pickerGeneration++
		thumbnailMu.Lock()
		thumbnailActiveGeneration = pickerGeneration
		for k := range thumbnailPending {
			delete(thumbnailPending, k)
		}
		for k := range thumbnailLoading {
			delete(thumbnailLoading, k)
		}
		thumbnailNotificationPending = false
		thumbnailCond.Broadcast()
		thumbnailMu.Unlock()
		for k, hbm := range tileCache {
			if hbm != 0 {
				call(procDeleteObject, hbm)
			}
			delete(tileCache, k)
		}
		call(procDestroyWindow, hwnd)
		return 0
	case WM_DESTROY:
		iconPickerWnd = 0
		return 0
	}
	r, _, _ := call(procDefWindowProcW, hwnd, uintptr(msg), w, l)
	return r
}

type RECT struct{ Left, Top, Right, Bottom int32 }
type PAINTSTRUCT struct {
	Hdc        uintptr
	FErase     int32
	RcPaint    RECT
	FRestore   int32
	FIncUpdate int32
	Reserved   [32]byte
}

func drawGallery(hwnd uintptr) {
	var ps PAINTSTRUCT
	hdc, _, _ := call(procBeginPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
	defer call(procEndPaint, hwnd, uintptr(unsafe.Pointer(&ps)))

	if pickerClientW == 0 {
		var rc RECT
		call(procGetClientRect, hwnd, uintptr(unsafe.Pointer(&rc)))
		pickerClientW = int(rc.Right)
		pickerClientH = int(rc.Bottom)
	}

	// Off-screen DC for flicker-free drawing
	memDC, _, _ := call(procCreateCompatibleDC, hdc)
	memBM, _, _ := call(procCreateCompatibleBitmap, hdc, uintptr(pickerClientW), uintptr(pickerClientH))
	call(procSelectObject, memDC, memBM)
	defer func() {
		// Blit to screen
		call(procBitBlt, hdc, 0, 0,
			uintptr(pickerClientW), uintptr(pickerClientH),
			memDC, 0, 0, 0x00CC0020) // SRCCOPY
		call(procDeleteObject, memBM)
		call(procDeleteDC, memDC)
	}()

	// Background
	bgBrush, _, _ := call(procCreateSolidBrush, 0x00F0F0F0)
	bgRect := RECT{0, 0, int32(pickerClientW), int32(pickerClientH)}
	call(procFillRect, memDC, uintptr(unsafe.Pointer(&bgRect)), bgBrush)
	call(procDeleteObject, bgBrush)

	// Header strip
	headerBrush, _, _ := call(procCreateSolidBrush, 0x00E0E0E0)
	headerRect := RECT{0, 0, int32(pickerClientW), GALLERY_TOP}
	call(procFillRect, memDC, uintptr(unsafe.Pointer(&headerRect)), headerBrush)
	call(procDeleteObject, headerBrush)

	if len(filteredIcons) == 0 {
		call(procSetBkMode, memDC, 1) // TRANSPARENT
		noRes := RECT{10, GALLERY_TOP + 20, int32(pickerClientW - 10), int32(pickerClientH)}
		noText := "No icons found. Try a different search."
		call(procDrawTextW, memDC,
			uintptr(unsafe.Pointer(u(noText))), uintptr(len([]rune(noText))),
			uintptr(unsafe.Pointer(&noRes)), 0x0001) // DT_CENTER
		return
	}

	cols := tilesPerRow()
	call(procSetBkMode, memDC, 1) // TRANSPARENT

	// Create memory DC for bitmap blitting. Reuse a small number of GDI objects
	// for the entire frame instead of creating/deleting brushes for every tile.
	bmpDC, _, _ := call(procCreateCompatibleDC, memDC)
	defer call(procDeleteDC, bmpDC)
	whiteBrush, _, _ := call(procCreateSolidBrush, 0x00FFFFFF)
	selectedBrush, _, _ := call(procCreateSolidBrush, 0x00D4EDFF)
	placeholderBrush, _, _ := call(procCreateSolidBrush, 0x00CCCCCC)
	selectionPen, _, _ := call(procCreatePen, 0, 2, uintptr(0x00CC5500))
	defer call(procDeleteObject, whiteBrush)
	defer call(procDeleteObject, selectedBrush)
	defer call(procDeleteObject, placeholderBrush)
	defer call(procDeleteObject, selectionPen)

	// Draw only rows intersecting the viewport. Previously we iterated every
	// asset on every repaint, which made scrolling progressively more expensive.
	firstRow := pickerScrollY / TILE_TOTAL
	lastRow := (pickerScrollY + (pickerClientH - GALLERY_TOP)) / TILE_TOTAL
	if firstRow > 0 {
		firstRow--
	}
	lastRow++
	start := firstRow * cols
	end := (lastRow + 1) * cols
	if start < 0 {
		start = 0
	}
	if end > len(filteredIcons) {
		end = len(filteredIcons)
	}
	if start >= end {
		return
	}

	for i := start; i < end; i++ {
		name := filteredIcons[i]
		col := i % cols
		row := i / cols
		tx := col * TILE_TOTAL
		ty := row*TILE_TOTAL + GALLERY_TOP - pickerScrollY

		if ty+TILE_TOTAL < GALLERY_TOP || ty > pickerClientH {
			continue
		}

		isSelected := i == selectedPickerIdx

		// Tile background
		tr := RECT{int32(tx + 2), int32(ty + 2), int32(tx + TILE_TOTAL - 2), int32(ty + TILE_TOTAL - 2)}
		tileBrush := whiteBrush
		if isSelected {
			tileBrush = selectedBrush
		}
		call(procFillRect, memDC, uintptr(unsafe.Pointer(&tr)), tileBrush)

		// Selection border
		if isSelected {
			oldPen, _, _ := call(procSelectObject, memDC, selectionPen)
			nullBrush, _, _ := call(procGetStockObject, 5) // NULL_BRUSH
			oldBrush, _, _ := call(procSelectObject, memDC, nullBrush)
			call(procRectangle, memDC,
				uintptr(tr.Left), uintptr(tr.Top), uintptr(tr.Right), uintptr(tr.Bottom))
			call(procSelectObject, memDC, oldPen)
			call(procSelectObject, memDC, oldBrush)
		}

		// Draw image
		imgX := tx + TILE_PADDING
		imgY := ty + TILE_PADDING

		hbm, ok := tileCache[name]
		if ok && hbm != 0 {
			call(procSelectObject, bmpDC, hbm)
			call(procBitBlt, memDC,
				uintptr(imgX), uintptr(imgY), TILE_SIZE, TILE_SIZE,
				bmpDC, 0, 0, 0x00CC0020) // SRCCOPY
		} else {
			// Fallback: grey placeholder with first letter
			phR := RECT{int32(imgX), int32(imgY), int32(imgX + TILE_SIZE), int32(imgY + TILE_SIZE)}
			call(procFillRect, memDC, uintptr(unsafe.Pointer(&phR)), placeholderBrush)
			initial := string([]rune(strings.ToUpper(name))[0:1])
			call(procDrawTextW, memDC,
				uintptr(unsafe.Pointer(u(initial))), 1,
				uintptr(unsafe.Pointer(&phR)), 0x0001|0x0004|0x0020) // CENTER|VCENTER|SINGLELINE
		}

		// Label
		shortName := strings.TrimSuffix(name, filepath.Ext(name))
		if len([]rune(shortName)) > 10 {
			shortName = string([]rune(shortName)[:9]) + "…"
		}
		lblR := RECT{int32(tx + 1), int32(ty + TILE_PADDING + TILE_SIZE + 1), int32(tx + TILE_TOTAL - 1), int32(ty + TILE_TOTAL - 2)}
		call(procDrawTextW, memDC,
			uintptr(unsafe.Pointer(u(shortName))), uintptr(len([]rune(shortName))),
			uintptr(unsafe.Pointer(&lblR)), 0x0001|0x0020) // DT_CENTER|DT_SINGLELINE
	}

	// Count label in header
	countText := fmt.Sprintf("%d icons", len(filteredIcons))
	if selectedPickerIdx >= 0 && selectedPickerIdx < len(filteredIcons) {
		countText = fmt.Sprintf("Selected: %s — press Select to apply",
			strings.TrimSuffix(filteredIcons[selectedPickerIdx], filepath.Ext(filteredIcons[selectedPickerIdx])))
	}
	statusR := RECT{10, 50, int32(pickerClientW - 120), GALLERY_TOP - 2}
	call(procDrawTextW, memDC,
		uintptr(unsafe.Pointer(u(countText))), uintptr(len([]rune(countText))),
		uintptr(unsafe.Pointer(&statusR)), 0x0020) // DT_SINGLELINE
}

func applyPickerSelection(hwnd uintptr) {
	if selectedPickerIdx < 0 || selectedPickerIdx >= len(filteredIcons) {
		return
	}
	name := filteredIcons[selectedPickerIdx]
	src := filepath.Join(assetsDir(), name)
	if selectedItem < 0 || selectedItem >= len(items) {
		msgbox(hwnd, "No desktop item selected in Customizer.", "Honeycomb", MB_OK|MB_ICONERROR)
		return
	}
	os.MkdirAll(iconDir(), 0755)
	ext := strings.ToLower(filepath.Ext(name))
	dstName := items[selectedItem].Skin + ext
	dst := filepath.Join(iconDir(), dstName)
	if err := copyFile(src, dst); err != nil {
		msgbox(hwnd, err.Error(), "Honeycomb", MB_OK|MB_ICONERROR)
		return
	}
	currentLogo = dstName
	msgbox(hwnd, "Icon '"+strings.TrimSuffix(name, filepath.Ext(name))+"' set!\nClick Apply in the Customizer to save.", "Honeycomb", MB_OK|MB_ICONINFO)
	call(procDestroyWindow, hwnd)
}

// ── Customizer helpers ─────────────────────────────────────────────────────────

func rainmeterRoot() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Documents", "Rainmeter")
}
func assetsDir() string {
	return filepath.Join(rainmeterRoot(), "Skins", "Honeycomb", "@Resources", "Assets")
}
func customFile() string {
	return filepath.Join(rainmeterRoot(), "Skins", "Honeycomb", "AutoGenerated", ".ControllerState", "customizations.json")
}
func iconDir() string {
	return filepath.Join(rainmeterRoot(), "Skins", "Honeycomb", "@Resources", "CustomIcons")
}
func loadCustom() map[string]Custom {
	m := map[string]Custom{}
	b, e := os.ReadFile(customFile())
	if e == nil {
		json.Unmarshal(b, &m)
	}
	return m
}
func saveCustom() {
	os.MkdirAll(filepath.Dir(customFile()), 0755)
	b, _ := json.MarshalIndent(custom, "", "  ")
	os.WriteFile(customFile(), b, 0644)
}
func loadSelectedCustom(hwnd uintptr) {
	if selectedItem < 0 || selectedItem >= len(items) {
		currentColor = ""
		currentLogo = ""
		updateCustomizerColorLabel(hwnd)
		return
	}
	c := custom[items[selectedItem].Skin]
	currentColor = c.Color
	currentLogo = c.Logo
	updateCustomizerColorLabel(hwnd)
}

func updateCustomizerColorLabel(hwnd uintptr) {
	labelText := "Hex color: Default"
	if currentColor != "" {
		labelText = "Hex color: " + currentColor
	}
	if customColorLabel != 0 {
		setText(customColorLabel, labelText)
	} else {
		// Fallback for an already-created Customizer if the stored handle is not available.
		_ = hwnd
	}
	setText(findChild(hwnd, 202), "Choose Color")
}

func loadItems() {
	path := filepath.Join(rainmeterRoot(), "Skins", "Honeycomb", "AutoGenerated", ".ControllerState", "items.json")
	b, e := os.ReadFile(path)
	if e != nil {
		return
	}
	// items.json may be written by PowerShell as UTF-8 with a BOM.
	// encoding/json rejects the leading BOM, which previously made the
	// customizer silently load zero desktop items and left the list blank.
	s := strings.TrimPrefix(string(b), "\uFEFF")
	var m map[string]string
	if json.Unmarshal([]byte(s), &m) != nil {
		return
	}
	items = items[:0]
	for ipath, skin := range m {
		items = append(items, DesktopItem{Path: ipath, Skin: skin, Name: displayName(ipath)})
	}
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
}

func displayName(path string) string {
	path = strings.TrimSpace(path)
	if strings.HasPrefix(path, "::{") {
		switch strings.ToLower(path) {
		case "::{20d04fe0-3aea-1069-a2d8-08002b30309d}":
			return "This PC"
		case "::{645ff040-5081-101b-9f08-00aa002f954e}":
			return "Recycle Bin"
		case "::{5399e694-6ce5-4d6c-8fce-1d8870fdcba0}":
			return "Control Panel"
		}
	}
	b := filepath.Base(strings.ReplaceAll(path, "\\", "/"))
	if strings.HasSuffix(strings.ToLower(b), ".lnk") {
		b = b[:len(b)-4]
	}
	return b
}

func openColorPicker(parent uintptr) {
	if colorPickerWnd != 0 {
		showWnd(colorPickerWnd, SW_RESTORE)
		call(procSetForegroundWindow, colorPickerWnd)
		return
	}
	colorPickerWnd = createWnd("HoneycombColorPicker", "Choose Hex Color",
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX,
		520, 220, 430, 360, parent, 0)
	if colorPickerWnd == 0 {
		colorPickerBusy = false
		enableWnd(findChild(parent, 202), true)
		return
	}

	label(colorPickerWnd, "Choose a color", 20, 18, 300, 24)
	label(colorPickerWnd, "Hex (RRGGBB):", 20, 270, 105, 24)
	edit := createWnd("EDIT", "#3A86FF", WS_CHILD|WS_VISIBLE|WS_TABSTOP|ES_LEFT|ES_AUTOHSCROLL,
		125, 266, 120, 28, colorPickerWnd, COLOR_EDIT_ID)
	if currentColor != "" {
		setText(edit, currentColor)
	}
	btn(colorPickerWnd, "Apply", COLOR_APPLY_ID, 265, 262, 70, 34)
	btn(colorPickerWnd, "Cancel", COLOR_CANCEL_ID, 345, 262, 70, 34)
	showWnd(colorPickerWnd, SW_SHOW)
	call(procSetForegroundWindow, colorPickerWnd)
}

var colorPalette = []uint32{
	0x00000000, 0x00000080, 0x00008000, 0x00008080, 0x00800000, 0x00800080, 0x00808000, 0x00C0C0C0,
	0x00808080, 0x000000FF, 0x0000FF00, 0x0000FFFF, 0x00FF0000, 0x00FF00FF, 0x00FFFF00, 0x00FFFFFF,
	0x001E90FF, 0x0032CD32, 0x00FF8C00, 0x00DC143C, 0x009370DB, 0x0000CED1, 0x00FF69B4, 0x00FFD700,
}

func colorPickerProc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case WM_PAINT:
		var ps PAINTSTRUCT
		hdc, _, _ := call(procBeginPaint, hwnd, uintptr(unsafe.Pointer(&ps)))
		defer call(procEndPaint, hwnd, uintptr(unsafe.Pointer(&ps)))

		for i, rgb := range colorPalette {
			col := i % 8
			row := i / 8
			x := 20 + col*48
			y := 55 + row*48
			brush, _, _ := call(procCreateSolidBrush, uintptr(rgb))
			r := RECT{int32(x), int32(y), int32(x + 38), int32(y + 38)}
			call(procFillRect, hdc, uintptr(unsafe.Pointer(&r)), brush)
			call(procDeleteObject, brush)
		}
		return 0

	case WM_LBUTTONDOWN:
		x := int(int16(l & 0xFFFF))
		y := int(int16(l >> 16))
		if x >= 20 && x < 20+8*48 && y >= 55 && y < 55+3*48 {
			col := (x - 20) / 48
			row := (y - 55) / 48
			idx := row*8 + col
			if idx >= 0 && idx < len(colorPalette) {
				rgb := colorPalette[idx]
				edit := findChild(hwnd, COLOR_EDIT_ID)
				setText(edit, fmt.Sprintf("#%02X%02X%02X", rgb&255, (rgb>>8)&255, (rgb>>16)&255))
			}
		}
		return 0

	case WM_COMMAND:
		id := int(loword(w))
		switch id {
		case COLOR_APPLY_ID:
			v := strings.TrimSpace(getText(findChild(hwnd, COLOR_EDIT_ID)))
			rgb, ok := parseHexRGB(v)
			if !ok {
				msgbox(hwnd, "Enter a color in #RRGGBB format.", "Invalid Color", MB_OK|MB_ICONERROR)
				return 0
			}
			postMsg(customWnd, WM_COLOR_DONE, uintptr(rgb), 1)
		case COLOR_CANCEL_ID:
			postMsg(customWnd, WM_COLOR_DONE, 0, 0)
		}
		return 0

	case WM_CLOSE:
		postMsg(customWnd, WM_COLOR_DONE, 0, 0)
		return 0
	case WM_DESTROY:
		colorPickerWnd = 0
		return 0
	}
	return callResult(procDefWindowProcW, hwnd, msg, w, l)
}

func callResult(pr *syscall.LazyProc, hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := call(pr, hwnd, uintptr(msg), w, l)
	return r
}

func parseHexRGB(v string) (uint32, bool) {
	v = strings.TrimSpace(v)
	if len(v) != 7 || v[0] != '#' {
		return 0, false
	}
	r, err1 := strconv.ParseUint(v[1:3], 16, 8)
	g, err2 := strconv.ParseUint(v[3:5], 16, 8)
	b, err3 := strconv.ParseUint(v[5:7], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, false
	}
	// COLORREF is 0x00BBGGRR.
	return uint32(r) | uint32(g)<<8 | uint32(b)<<16, true
}

func uploadLogo(hwnd uintptr) {
	type OPENFILENAME struct {
		lStructSize       uint32
		hwndOwner         uintptr
		hInstance         uintptr
		lpstrFilter       *uint16
		lpstrCustomFilter *uint16
		nMaxCustFilter    uint32
		nFilterIndex      uint32
		lpstrFile         *uint16
		nMaxFile          uint32
		lpstrFileTitle    *uint16
		nMaxFileTitle     uint32
		lpstrInitialDir   *uint16
		lpstrTitle        *uint16
		Flags             uint32
		nFileOffset       uint16
		nFileExtension    uint16
		lpstrDefExt       *uint16
		lCustData         uintptr
		lpfnHook          uintptr
		lpTemplateName    *uint16
		pvReserved        uintptr
		dwReserved        uint32
		FlagsEx           uint32
	}
	buf := make([]uint16, 32768)
	filter := u("Image Files\x00*.png;*.jpg;*.jpeg;*.ico;*.webp\x00All Files\x00*.*\x00\x00")
	of := OPENFILENAME{
		lStructSize: uint32(unsafe.Sizeof(OPENFILENAME{})),
		hwndOwner:   hwnd,
		lpstrFilter: filter,
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		Flags:       OFN_EXPLORER | OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST | OFN_HIDEREADONLY,
	}
	r, _, _ := call(procGetOpenFileNameW, uintptr(unsafe.Pointer(&of)))
	if r == 0 {
		return
	}
	src := syscall.UTF16ToString(buf)
	if selectedItem < 0 || selectedItem >= len(items) {
		return
	}
	os.MkdirAll(iconDir(), 0755)
	ext := strings.ToLower(filepath.Ext(src))
	if ext == "" {
		ext = ".png"
	}
	dstName := items[selectedItem].Skin + ext
	if err := copyFile(src, filepath.Join(iconDir(), dstName)); err != nil {
		msgbox(hwnd, err.Error(), "Upload Logo", MB_OK|MB_ICONERROR)
		return
	}
	currentLogo = dstName
}

func copyFile(a, b string) error {
	in, e := os.Open(a)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.Create(b)
	if e != nil {
		return e
	}
	defer out.Close()
	_, e = io.Copy(out, in)
	return e
}

func applyCustomizationAsync(hwnd uintptr) {
	if selectedItem < 0 || selectedItem >= len(items) {
		return
	}
	it := items[selectedItem]
	c := Custom{Color: currentColor, Logo: currentLogo}
	custom[it.Skin] = c
	enableWnd(findChild(hwnd, 204), false)
	enableWnd(findChild(hwnd, 205), false)
	setText(hwnd, "Honeycomb Customizer — Applying…")
	go func(skin string, cust Custom, target uintptr) {
		saveCustom()
		ok := patchINI(skin, cust)
		refreshSkin(skin)
		if ok {
			postMsg(target, WM_APPLY_DONE, 0, 0)
		} else {
			postMsg(target, WM_APPLY_ERR, 0, 0)
		}
	}(it.Skin, c, hwnd)
}

func resetCustomizationAsync(hwnd uintptr) {
	if selectedItem < 0 || selectedItem >= len(items) {
		return
	}
	it := items[selectedItem]
	delete(custom, it.Skin)
	currentColor = ""
	currentLogo = ""
	enableWnd(findChild(hwnd, 204), false)
	enableWnd(findChild(hwnd, 205), false)
	setText(hwnd, "Honeycomb Customizer — Resetting…")
	go func(skin string, target uintptr) {
		saveCustom()
		patchINI(skin, Custom{})
		refreshSkin(skin)
		postMsg(target, WM_RESET_DONE, 0, 0)
	}(it.Skin, hwnd)
}

func patchINI(skin string, c Custom) bool {
	path := filepath.Join(rainmeterRoot(), "Skins", "Honeycomb", "AutoGenerated", skin, skin+".ini")
	b, e := os.ReadFile(path)
	if e != nil {
		return false
	}
	lines := strings.Split(string(b), "\n")
	section := ""
	hexTint := colorTint(c.Color)
	for i := 0; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			section = strings.Trim(t, "[]")
		}
		if section == "MeterHex" && strings.HasPrefix(t, "ImageTint=") {
			if hexTint == "" {
				lines = append(lines[:i], lines[i+1:]...)
				i--
			} else {
				lines[i] = "ImageTint=" + hexTint
			}
		}
	}
	if hexTint != "" {
		section = ""
		for i := 0; i < len(lines); i++ {
			t := strings.TrimSpace(lines[i])
			if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
				section = strings.Trim(t, "[]")
			}
			if section == "MeterHex" && strings.HasPrefix(t, "ImageName=") {
				lines = append(lines[:i+1], append([]string{"ImageTint=" + hexTint}, lines[i+1:]...)...)
				break
			}
		}
	}
	section = ""
	for i := 0; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			section = strings.Trim(t, "[]")
		}
		if section == "MeterIcon" && strings.HasPrefix(t, "ImageName=") {
			if c.Logo != "" {
				lines[i] = "ImageName=#@#CustomIcons\\" + c.Logo
			} else {
				lines[i] = "ImageName=#CURRENTPATH#icon.png"
			}
			break
		}
	}
	os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0644)
	return true
}

func colorTint(v string) string {
	if v == "" {
		return ""
	}
	if strings.HasPrefix(v, "#") && len(v) == 7 {
		return fmt.Sprintf("%d,%d,%d,255", hexByte(v[1:3]), hexByte(v[3:5]), hexByte(v[5:7]))
	}
	return v
}
func hexByte(s string) int { n, _ := strconv.ParseUint(s, 16, 8); return int(n) }

func refreshSkin(skin string) {
	if _, e := os.Stat(rainmeterExe); e != nil {
		return
	}
	cmd := exec.Command(rainmeterExe, "!Refresh", "Honeycomb\\AutoGenerated\\"+skin)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: CREATE_NO_WINDOW}
	_ = cmd.Start()
}
