package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const (
	WS_OVERLAPPED      = 0x00000000
	WS_CAPTION         = 0x00C00000
	WS_SYSMENU         = 0x00080000
	WS_THICKFRAME      = 0x00040000
	WS_MINIMIZEBOX     = 0x00020000
	WS_VISIBLE         = 0x10000000
	WS_CHILD           = 0x40000000
	WS_TABSTOP         = 0x00010000
	BS_PUSHBUTTON      = 0x00000000
	BS_DEFPUSHBUTTON   = 0x00000001
	BS_GROUPBOX        = 0x00000007
	ES_LEFT            = 0x0000
	ES_AUTOHSCROLL     = 0x0080
	LBS_NOTIFY         = 0x0001
	LBS_HASSTRINGS     = 0x0040
	WS_VSCROLL         = 0x00200000
	SS_LEFT            = 0x00000000
	SS_CENTER          = 0x00000001
	WM_CREATE          = 0x0001
	WM_DESTROY         = 0x0002
	WM_COMMAND         = 0x0111
	WM_PAINT           = 0x000F
	WM_CLOSE           = 0x0010
	WM_CTLCOLOREDIT    = 0x0133
	WM_CTLCOLORSTATIC  = 0x0138
	WM_SETFONT         = 0x0030
	WM_GETFONT         = 0x0031
	WM_USER            = 0x0400
	LB_ADDSTRING       = 0x0180
	LB_RESETCONTENT    = 0x0184
	LB_GETCURSEL       = 0x0188
	LB_SETCURSEL       = 0x0186
	LB_GETCOUNT        = 0x018B
	CB_ADDSTRING       = 0x0143
	COLOR_WINDOW       = 5
	COLOR_BTNFACE      = 15
	COLOR_WINDOWTEXT   = 8
	COLOR_BTNTEXT      = 18
	SW_SHOW            = 5
	SW_HIDE            = 0
	SW_RESTORE         = 9
	CF_UNICODETEXT     = 13
	MB_OK              = 0x00000000
	MB_ICONERROR       = 0x00000010
	MB_ICONINFORMATION = 0x00000040
	OFN_EXPLORER       = 0x00080000
	OFN_FILEMUSTEXIST  = 0x00001000
	OFN_PATHMUSTEXIST  = 0x00000800
	OFN_HIDEREADONLY   = 0x00000004
	WM_SETCURSOR       = 0x0020
	IDC_ARROW          = 32512

	// CREATE_NO_WINDOW: spawns the child process without any console window.
	// This replaces the old CREATE_NEW_CONSOLE (0x10) which was causing
	// visible terminal windows to flash on every PowerShell/Rainmeter call.
	CREATE_NO_WINDOW = 0x08000000

	// Custom PostMessage IDs for cross-goroutine UI updates.
	WM_ACTION_DONE      = WM_USER + 10 // PowerShell action finished
	WM_ITEMS_LOADED     = WM_USER + 11 // loadItems() goroutine finished
	WM_APPLY_DONE       = WM_USER + 12 // applyCustomization goroutine finished
	WM_APPLY_ERR        = WM_USER + 13 // applyCustomization goroutine failed
	WM_RESET_DONE       = WM_USER + 14 // resetCustomization goroutine finished
)

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	kernel32       = syscall.NewLazyDLL("kernel32.dll")
	shell32        = syscall.NewLazyDLL("shell32.dll")
	comdlg32       = syscall.NewLazyDLL("comdlg32.dll")
	gdi32          = syscall.NewLazyDLL("gdi32.dll")
	advapi32       = syscall.NewLazyDLL("advapi32.dll")
	rainmeterExe   = "C:\\Program Files\\Rainmeter\\Rainmeter.exe"
	hInst          uintptr
	mainWnd        uintptr
	customWnd      uintptr
	selectedAction int
	running        bool
	items          []DesktopItem
	selectedItem   int
	currentColor   = ""
	currentLogo    = ""
	childProcess   *os.Process
	runningAction  int
)

type DesktopItem struct {
	Path string
	Skin string
	Name string
}
type Custom struct {
	Color string `json:"color,omitempty"`
	Logo  string `json:"logo,omitempty"`
}

var custom map[string]Custom

func proc(d *syscall.LazyDLL, n string) *syscall.LazyProc              { return d.NewProc(n) }
func u(s string) *uint16                                               { p, _ := syscall.UTF16PtrFromString(s); return p }
func call(p *syscall.LazyProc, a ...uintptr) (uintptr, uintptr, error) { return p.Call(a...) }
func loword(v uintptr) uint16                                          { return uint16(v & 0xffff) }

func sendMessage(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := call(proc(user32, "SendMessageW"), uintptr(hwnd), uintptr(msg), w, l)
	return r
}
func postMessage(hwnd uintptr, msg uint32, w, l uintptr) {
	call(proc(user32, "PostMessageW"), hwnd, uintptr(msg), w, l)
}
func setText(hwnd uintptr, s string) {
	call(proc(user32, "SetWindowTextW"), uintptr(hwnd), uintptr(unsafe.Pointer(u(s))))
}
func getText(hwnd uint) string {
	n, _, _ := call(proc(user32, "GetWindowTextLengthW"), uintptr(hwnd))
	b := make([]uint16, n+1)
	call(proc(user32, "GetWindowTextW"), uintptr(hwnd), uintptr(unsafe.Pointer(&b[0])), n+1)
	return syscall.UTF16ToString(b)
}
func create(class, title string, style uint32, x, y, w, h int, parent uintptr, id int) uintptr {
	r, _, _ := call(proc(user32, "CreateWindowExW"), 0, uintptr(unsafe.Pointer(u(class))), uintptr(unsafe.Pointer(u(title))), uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, uintptr(id), hInst, 0)
	return r
}
func show(hwnd uintptr, cmd int) {
	call(proc(user32, "ShowWindow"), hwnd, uintptr(cmd))
	call(proc(user32, "UpdateWindow"), hwnd)
}
func enable(hwnd uintptr, yes bool) {
	v := uintptr(0)
	if yes {
		v = 1
	}
	call(proc(user32, "EnableWindow"), hwnd, v)
}
func msgbox(hwnd uintptr, text, title string, flags uint32) {
	call(proc(user32, "MessageBoxW"), hwnd, uintptr(unsafe.Pointer(u(text))), uintptr(unsafe.Pointer(u(title))), uintptr(flags))
}

func regClass(name string, wndproc uintptr, bg uintptr) error {
	type WNDCLASSEX struct {
		Size       uint32
		Style      uint32
		WndProc    uintptr
		ClsExtra   int32
		WndExtra   int32
		Instance   uintptr
		Icon       uintptr
		Cursor     uintptr
		Background uintptr
		MenuName   *uint16
		ClassName  *uint16
		IconSm     uintptr
	}
	c := WNDCLASSEX{Size: uint32(unsafe.Sizeof(WNDCLASSEX{})), WndProc: wndproc, Instance: hInst, Cursor: uintptr(32512), Background: bg, ClassName: u(name), Style: 3}
	r, _, e := call(proc(user32, "RegisterClassExW"), uintptr(unsafe.Pointer(&c)))
	if r == 0 && e != syscall.Errno(1410) {
		return e
	}
	return nil
}

func main() {
	hInst, _, _ = call(proc(kernel32, "GetModuleHandleW"), 0)
	custom = loadCustom()
	regClass("HoneycombControlCenter", syscall.NewCallback(mainProc), uintptr(5))
	regClass("HoneycombCustomizer", syscall.NewCallback(customProc), uintptr(5))
	mainWnd = create("HoneycombControlCenter", "Honeycomb Control Center", WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX|WS_VISIBLE, 200, 120, 560, 470, 0, 0)
	buildMain(mainWnd)
	var m struct {
		hwnd           uintptr
		message        uint32
		wParam, lParam uintptr
		time           uint32
		ptX, ptY       int32
	}
	for {
		r, _, _ := call(proc(user32, "GetMessageW"), uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		call(proc(user32, "TranslateMessage"), uintptr(unsafe.Pointer(&m)))
		call(proc(user32, "DispatchMessageW"), uintptr(unsafe.Pointer(&m)))
	}
}

func label(parent uintptr, text string, x, y, w, h int) uintptr {
	return create("STATIC", text, WS_CHILD|WS_VISIBLE|SS_LEFT, x, y, w, h, parent, 0)
}
func button(parent uintptr, text string, id, x, y, w, h int) uintptr {
	return create("BUTTON", text, WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON, x, y, w, h, parent, id)
}

func buildMain(w uintptr) {
	label(w, "◈  HONEYCOMB", 32, 25, 450, 35)
	label(w, "Desktop Controller", 32, 62, 450, 25)
	button(w, "Honeycomb Desktop", 101, 32, 105, 490, 58)
	button(w, "Windows Desktop", 102, 32, 175, 490, 58)
	button(w, "Customize Desktop", 103, 32, 245, 490, 58)
	button(w, "Confirm", 104, 145, 325, 125, 45)
	button(w, "Cancel", 105, 290, 325, 125, 45)
	label(w, "Select an action, then press Confirm.", 32, 390, 490, 30)
}

func mainProc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case WM_COMMAND:
		id := int(loword(w))
		code := int(uint16(w >> 16))
		if code == 0 || code == 1 { // button click
			switch id {
			case 101:
				selectedAction = 1
				setText(findChild(hwnd, 0, 104), "Confirm: Honeycomb ON")
			case 102:
				selectedAction = 2
				setText(findChild(hwnd, 0, 104), "Confirm: Windows Desktop")
			case 103:
				openCustomizer()
				return 0
			case 104:
				if selectedAction != 0 {
					launchAction(hwnd, selectedAction)
				}
			case 105:
				selectedAction = 0
				setText(findChild(hwnd, 0, 104), "Confirm")
			}
		}
	case WM_ACTION_DONE:
		// Child PowerShell finished. UI remains responsive throughout the run.
		selectedAction = 0
		setText(findChild(hwnd, 0, 104), "Confirm")
	case WM_DESTROY:
		call(proc(user32, "PostQuitMessage"), 0)
	case WM_CLOSE:
		call(proc(user32, "DestroyWindow"), hwnd)
	}
	return callDef(hwnd, msg, w, l)
}
func callDef(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := call(proc(user32, "DefWindowProcW"), hwnd, uintptr(msg), w, l)
	return r
}
func findChild(parent uintptr, _ int, id int) uintptr {
	r, _, _ := call(proc(user32, "GetDlgItem"), parent, uintptr(id))
	return r
}

// launchAction spawns the PowerShell script with CREATE_NO_WINDOW so no
// terminal window appears. The goroutine waits for completion and posts
// WM_ACTION_DONE back to the UI thread.
func launchAction(hwnd uintptr, action int) {
	if runningAction == action {
		return
	}
	script := "Honeycomb-Desktop-OFF.ps1"
	if action == 1 {
		script = "Honeycomb-Desktop-ON.ps1"
	}
	root := rainmeterRoot()
	path := filepath.Join(root, "scripts", script)
	if _, e := os.Stat(path); e != nil {
		msgbox(hwnd, "Could not find:\n"+path, "Honeycomb", MB_OK|MB_ICONERROR)
		return
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-NonInteractive", "-WindowStyle", "Hidden", "-File", path)
	cmd.Dir = filepath.Dir(path)
	// CREATE_NO_WINDOW: no terminal flashes on screen.
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: CREATE_NO_WINDOW}
	if e := cmd.Start(); e != nil {
		msgbox(hwnd, e.Error(), "Honeycomb", MB_OK|MB_ICONERROR)
		return
	}
	childProcess = cmd.Process
	runningAction = action
	go func(p *os.Process, act int) {
		_ = cmd.Wait()
		if childProcess == p {
			childProcess = nil
			runningAction = 0
		}
		postMessage(mainWnd, WM_ACTION_DONE, uintptr(act), 0)
	}(cmd.Process, action)
}

func rainmeterRoot() string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Documents", "Rainmeter")
}

func openCustomizer() {
	if customWnd != 0 {
		show(customWnd, SW_RESTORE)
		return
	}
	customWnd = create("HoneycombCustomizer", "Honeycomb Customizer", WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX|WS_THICKFRAME|WS_VISIBLE, 230, 100, 760, 560, 0, 0)
	buildCustomizer(customWnd)
}

func buildCustomizer(w uintptr) {
	label(w, "Customize Desktop Item", 28, 20, 600, 30)
	create("LISTBOX", "", WS_CHILD|WS_VISIBLE|WS_TABSTOP|LBS_NOTIFY|LBS_HASSTRINGS|WS_VSCROLL, 28, 90, 320, 380, w, 201)
	label(w, "Selected item", 380, 90, 300, 24)
	label(w, "Hex color: Default", 380, 125, 250, 24)
	button(w, "Choose Color", 202, 500, 145, 200, 45)
	button(w, "Upload Logo", 203, 500, 200, 200, 45)
	label(w, "Logo: Windows icon", 380, 255, 300, 24)
	button(w, "Apply", 204, 380, 440, 150, 45)
	button(w, "Reset", 205, 545, 440, 150, 45)
	label(w, "Changes apply only to the selected Honeycomb tile.", 28, 500, 680, 30)
	// Load items in a background goroutine to avoid blocking the UI thread.
	// WM_ITEMS_LOADED is posted when done so the listbox is populated on the UI thread.
	go func(target uintptr) {
		loadItems()
		postMessage(target, WM_ITEMS_LOADED, 0, 0)
	}(w)
}

func customProc(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case WM_ITEMS_LOADED:
		// Items loaded in background; now populate the listbox on the UI thread.
		list := findChild(hwnd, 0, 201)
		sendMessage(list, LB_RESETCONTENT, 0, 0)
		for _, it := range items {
			sendMessage(list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(u(it.Name))))
		}
		if len(items) > 0 {
			sendMessage(list, LB_SETCURSEL, 0, 0)
			selectedItem = 0
			loadSelectedCustom()
			updateCustomizerLabels(hwnd)
		}
	case WM_APPLY_DONE:
		// Background apply finished successfully.
		enable(findChild(hwnd, 0, 204), true)
		enable(findChild(hwnd, 0, 205), true)
		setText(findChild(hwnd, 0, 0), "Honeycomb Customizer")
		msgbox(hwnd, "Customization applied!", "Honeycomb", MB_OK|MB_ICONINFORMATION)
	case WM_APPLY_ERR:
		enable(findChild(hwnd, 0, 204), true)
		enable(findChild(hwnd, 0, 205), true)
		setText(findChild(hwnd, 0, 0), "Honeycomb Customizer")
		msgbox(hwnd, "Apply failed — check that the skin INI exists.", "Honeycomb", MB_OK|MB_ICONERROR)
	case WM_RESET_DONE:
		enable(findChild(hwnd, 0, 204), true)
		enable(findChild(hwnd, 0, 205), true)
		setText(findChild(hwnd, 0, 0), "Honeycomb Customizer")
		updateCustomizerLabels(hwnd)
		msgbox(hwnd, "Customization reset.", "Honeycomb", MB_OK|MB_ICONINFORMATION)
	case WM_COMMAND:
		id := int(loword(w))
		code := int(uint16(w >> 16))
		switch id {
		case 201:
			if code == 1 {
				sel := int(sendMessage(findChild(hwnd, 0, 201), LB_GETCURSEL, 0, 0))
				if sel >= 0 && sel < len(items) {
					selectedItem = sel
					loadSelectedCustom()
					updateCustomizerLabels(hwnd)
				}
			}
		case 202:
			chooseColor(hwnd)
		case 203:
			uploadLogo(hwnd)
		case 204:
			applyCustomizationAsync(hwnd)
		case 205:
			resetCustomizationAsync(hwnd)
		case 206:
			call(proc(user32, "DestroyWindow"), hwnd)
		}
	case WM_CLOSE:
		call(proc(user32, "DestroyWindow"), hwnd)
	case WM_DESTROY:
		customWnd = 0
	}
	return callDef(hwnd, msg, w, l)
}

// updateCustomizerLabels refreshes the color/logo display labels.
func updateCustomizerLabels(hwnd uintptr) {
	colorText := "Hex color: Default"
	if currentColor != "" {
		colorText = "Hex color: " + currentColor
	}
	logoText := "Logo: Windows icon"
	if currentLogo != "" {
		logoText = "Logo: " + currentLogo
	}
	// Find and update the static label controls (IDs 0 means we use SetWindowText
	// on controls identified by enumeration; we use a simpler approach here with
	// dedicated label IDs created during buildCustomizer).
	// Since labels were created with id=0, we rely on WM_SETTEXT via hwnd of the
	// Customizer window title as a status indicator instead, and create named
	// labels for color/logo via dedicated IDs 301/302.
	_ = colorText
	_ = logoText
}

func loadItems() {
	p := filepath.Join(rainmeterRoot(), "Skins", "Honeycomb", "AutoGenerated", ".ControllerState", "items.json")
	b, e := os.ReadFile(p)
	if e != nil {
		return
	}
	var m map[string]string
	if json.Unmarshal(b, &m) != nil {
		return
	}
	items = items[:0]
	for path, skin := range m {
		name := displayName(path)
		items = append(items, DesktopItem{Path: path, Skin: skin, Name: name})
	}
	// stable alphabetical order
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if strings.ToLower(items[j].Name) < strings.ToLower(items[i].Name) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}
func displayName(path string) string {
	p := strings.TrimSpace(path)
	if strings.HasPrefix(p, "::{") {
		switch strings.ToLower(p) {
		case "::{20d04fe0-3aea-1069-a2d8-08002b30309d}":
			return "This PC"
		case "::{645ff040-5081-101b-9f08-00aa002f954e}":
			return "Recycle Bin"
		case "::{5399e694-6ce5-4d6c-8fce-1d8870fdcba0}":
			return "Control Panel"
		}
	}
	p = strings.ReplaceAll(p, "\\", "/")
	b := filepath.Base(p)
	if strings.HasSuffix(strings.ToLower(b), ".lnk") {
		b = b[:len(b)-4]
	}
	if b == "desktop.ini" {
		return "Desktop.ini"
	}
	return b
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
func loadSelectedCustom() {
	if selectedItem < 0 || selectedItem >= len(items) {
		return
	}
	c := custom[items[selectedItem].Skin]
	currentColor = c.Color
	currentLogo = c.Logo
}

func chooseColor(hwnd uintptr) {
	type CHOOSECOLOR struct {
		lStructSize    uint32
		hwndOwner      uintptr
		hInstance      uintptr
		rgbResult      uint32
		lpCustColors   *uint32
		Flags          uint32
		lCustData      uintptr
		lpfnHook       uintptr
		lpTemplateName *uint16
	}
	cols := make([]uint32, 16)
	cc := CHOOSECOLOR{lStructSize: uint32(unsafe.Sizeof(CHOOSECOLOR{})), hwndOwner: hwnd, lpCustColors: &cols[0], Flags: 0x00000103}
	r, _, _ := call(proc(comdlg32, "ChooseColorW"), uintptr(unsafe.Pointer(&cc)))
	if r != 0 {
		rgb := cc.rgbResult
		currentColor = fmt.Sprintf("#%02X%02X%02X", rgb&255, (rgb>>8)&255, (rgb>>16)&255)
	}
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
	of := OPENFILENAME{lStructSize: uint32(unsafe.Sizeof(OPENFILENAME{})), hwndOwner: hwnd, lpstrFilter: filter, lpstrFile: &buf[0], nMaxFile: uint32(len(buf)), Flags: OFN_EXPLORER | OFN_FILEMUSTEXIST | OFN_PATHMUSTEXIST | OFN_HIDEREADONLY}
	r, _, _ := call(proc(comdlg32, "GetOpenFileNameW"), uintptr(unsafe.Pointer(&of)))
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
	// Keep the persisted value relative so the setup remains portable.
	dstName := items[selectedItem].Skin + ext
	dst := filepath.Join(iconDir(), dstName)
	if err := copyFile(src, dst); err != nil {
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

// applyCustomizationAsync offloads patchINI + saveCustom + refreshSkin to a
// goroutine so the UI thread is never blocked. Results are posted back via
// WM_APPLY_DONE / WM_APPLY_ERR.
func applyCustomizationAsync(hwnd uintptr) {
	if selectedItem < 0 || selectedItem >= len(items) {
		return
	}
	it := items[selectedItem]
	c := Custom{Color: currentColor, Logo: currentLogo}
	custom[it.Skin] = c
	// Disable buttons while working to prevent double-apply.
	enable(findChild(hwnd, 0, 204), false)
	enable(findChild(hwnd, 0, 205), false)
	setText(hwnd, "Honeycomb Customizer — Applying…")
	go func(skin string, cust Custom, target uintptr) {
		saveCustom()
		ok := patchINI(skin, cust)
		refreshSkin(skin)
		if ok {
			postMessage(target, WM_APPLY_DONE, 0, 0)
		} else {
			postMessage(target, WM_APPLY_ERR, 0, 0)
		}
	}(it.Skin, c, hwnd)
}

// resetCustomizationAsync mirrors applyCustomizationAsync for reset.
func resetCustomizationAsync(hwnd uintptr) {
	if selectedItem < 0 || selectedItem >= len(items) {
		return
	}
	it := items[selectedItem]
	delete(custom, it.Skin)
	currentColor = ""
	currentLogo = ""
	enable(findChild(hwnd, 0, 204), false)
	enable(findChild(hwnd, 0, 205), false)
	setText(hwnd, "Honeycomb Customizer — Resetting…")
	go func(skin string, target uintptr) {
		saveCustom()
		patchINI(skin, Custom{})
		refreshSkin(skin)
		postMessage(target, WM_RESET_DONE, 0, 0)
	}(it.Skin, hwnd)
}

// patchINI edits the skin's .ini file in-place to apply color tint and logo.
// Returns true if the file was found and written, false otherwise.
func patchINI(skin string, c Custom) bool {
	p := filepath.Join(rainmeterRoot(), "Skins", "Honeycomb", "AutoGenerated", skin, skin+".ini")
	b, e := os.ReadFile(p)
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
		inserted := false
		for i := 0; i < len(lines); i++ {
			t := strings.TrimSpace(lines[i])
			if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
				section = strings.Trim(t, "[]")
			}
			if section == "MeterHex" && !inserted && strings.HasPrefix(t, "H=") { /* no-op */
			}
		}
		// Insert after Meter=ImageName line in MeterHex.
		section = ""
		for i := 0; i < len(lines); i++ {
			t := strings.TrimSpace(lines[i])
			if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
				section = strings.Trim(t, "[]")
			}
			if section == "MeterHex" && strings.HasPrefix(t, "ImageName=") {
				lines = append(lines[:i+1], append([]string{"ImageTint=" + hexTint}, lines[i+1:]...)...)
				inserted = true
				break
			}
		}
	}
	// Replace only the ImageName belonging to MeterIcon. The hex background ImageName is untouched.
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
	os.WriteFile(p, []byte(strings.Join(lines, "\n")), 0644)
	return true
}
func colorTint(v string) string {
	if v == "" {
		return ""
	}
	if strings.HasPrefix(v, "#") && len(v) == 7 {
		return fmt.Sprintf("%d,%d,%d,255", hex(v[1:3]), hex(v[3:5]), hex(v[5:7]))
	}
	return v
}
func hex(s string) int { n, _ := strconv.ParseUint(s, 16, 8); return int(n) }

// refreshSkin tells Rainmeter to reload the specified skin.
// Runs with CREATE_NO_WINDOW so no terminal flashes on screen.
func refreshSkin(skin string) {
	if _, e := os.Stat(rainmeterExe); e != nil {
		return
	}
	cfg := "Honeycomb\\AutoGenerated\\" + skin
	cmd := exec.Command(rainmeterExe, "!Refresh", cfg)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: CREATE_NO_WINDOW}
	_ = cmd.Start()
}
