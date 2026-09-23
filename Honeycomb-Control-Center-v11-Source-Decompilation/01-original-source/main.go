package main

import (
    "encoding/json"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "sync"
    "time"
    "syscall"
    "unsafe"
)

var (
    user32   = syscall.NewLazyDLL("user32.dll")
    kernel32 = syscall.NewLazyDLL("kernel32.dll")
    shell32  = syscall.NewLazyDLL("shell32.dll")
    comdlg32 = syscall.NewLazyDLL("comdlg32.dll")
    gdi32    = syscall.NewLazyDLL("gdi32.dll")

    procRegisterClassEx  = user32.NewProc("RegisterClassExW")
    procCreateWindowEx   = user32.NewProc("CreateWindowExW")
    procDefWindowProc    = user32.NewProc("DefWindowProcW")
    procShowWindow       = user32.NewProc("ShowWindow")
    procGetMessage       = user32.NewProc("GetMessageW")
    procTranslateMessage = user32.NewProc("TranslateMessage")
    procDispatchMessage  = user32.NewProc("DispatchMessageW")
    procPostQuitMessage  = user32.NewProc("PostQuitMessage")
    procDestroyWindow    = user32.NewProc("DestroyWindow")
    procSendMessage      = user32.NewProc("SendMessageW")
    procSetWindowText    = user32.NewProc("SetWindowTextW")
    procGetWindowText    = user32.NewProc("GetWindowTextW")
    procSetFocus         = user32.NewProc("SetFocus")
    procSetForeground    = user32.NewProc("SetForegroundWindow")
    procBringToTop       = user32.NewProc("BringWindowToTop")
    procSetActiveWindow  = user32.NewProc("SetActiveWindow")
    procMessageBox       = user32.NewProc("MessageBoxW")
    procGetModuleHandle  = kernel32.NewProc("GetModuleHandleW")
    procLoadCursor       = user32.NewProc("LoadCursorW")
    procSetCursor        = user32.NewProc("SetCursor")
    procGetSysColorBrush = user32.NewProc("GetSysColorBrush")
    procGetStockObject   = gdi32.NewProc("GetStockObject")
    procChooseColor      = comdlg32.NewProc("ChooseColorW")
    procGetOpenFileName  = comdlg32.NewProc("GetOpenFileNameW")
    procCreateProcess    = kernel32.NewProc("CreateProcessW")
    procCloseHandle      = kernel32.NewProc("CloseHandle")
    procWaitForSingle    = kernel32.NewProc("WaitForSingleObject")
    procGetExitCode      = kernel32.NewProc("GetExitCodeProcess")
    procPostMessage      = user32.NewProc("PostMessageW")
    procGetParent        = user32.NewProc("GetParent")
    procGetDlgCtrlID     = user32.NewProc("GetDlgCtrlID")
    procCreateSolidBrush = gdi32.NewProc("CreateSolidBrush")
)

const (
    SW_SHOW             = 5
    SW_MINIMIZE         = 6
    WS_OVERLAPPEDWINDOW = 0x00CF0000
    WS_CHILD            = 0x40000000
    WS_VISIBLE          = 0x10000000
    WS_TABSTOP          = 0x00010000
    WS_BORDER           = 0x00800000
    WS_VSCROLL          = 0x00200000
    BS_PUSHBUTTON       = 0x00000000
    BS_DEFPUSHBUTTON    = 0x00000001
    SS_LEFT             = 0x00000000
    LBS_NOTIFY          = 0x0001
    LBS_NOINTEGRALHEIGHT = 0x0100
    LB_ADDSTRING        = 0x0180
    LB_GETCURSEL        = 0x0188
    LB_SETCURSEL        = 0x0186
    LB_RESETCONTENT     = 0x0184
    WM_CREATE           = 0x0001
    WM_DESTROY          = 0x0002
    WM_COMMAND          = 0x0111
    WM_CLOSE            = 0x0010
    WM_SETFONT          = 0x0030
    WM_SETTEXT          = 0x000C
    WM_CTLCOLORSTATIC   = 0x0138
    WM_SETCURSOR        = 0x0020
    WM_APP              = 0x8000
    WM_PROCESS_DONE     = WM_APP + 1
    WM_ITEMS_LOADED     = WM_APP + 2
    WM_ITEMS_TOTAL      = WM_APP + 3
    WM_ITEM_PROGRESS    = WM_APP + 4
    WM_FORCE_FOREGROUND = WM_APP + 5
    BN_CLICKED          = 0
    LBN_SELCHANGE       = 1
    ES_MULTILINE        = 0x0004
    ES_AUTOVSCROLL      = 0x0040
    ES_AUTOHSCROLL      = 0x0080
    ES_READONLY         = 0x0800
    ES_NOHIDESEL        = 0x0100
    EM_SETSEL           = 0x00B1
    EM_REPLACESEL       = 0x00C2
    WM_CTLCOLOREDIT     = 0x0133
    ANSI_FIXED_FONT     = 11
    BLACK_BRUSH         = 4
    COLOR_WINDOW        = 5
    DEFAULT_GUI_FONT    = 17
    MB_OK               = 0
    MB_ICONINFORMATION  = 0x40
    MB_ICONERROR        = 0x10
    CREATE_NEW_CONSOLE  = 0x00000010
    STILL_ACTIVE        = 259
    OFN_FILEMUSTEXIST   = 0x00001000
    OFN_PATHMUSTEXIST   = 0x00000800
    OFN_EXPLORER        = 0x00080000
    OFN_HIDEREADONLY    = 0x00000004
)

type WNDCLASSEX struct {
    cbSize        uint32
    style         uint32
    lpfnWndProc   uintptr
    cbClsExtra    int32
    cbWndExtra    int32
    hInstance     uintptr
    hIcon         uintptr
    hCursor       uintptr
    hbrBackground uintptr
    lpszMenuName  *uint16
    lpszClassName *uint16
    hIconSm       uintptr
}

type POINT struct{ X, Y int32 }
type STARTUPINFO struct {
    cb uint32
    lpReserved *uint16
    desktop *uint16
    title *uint16
    dwX, dwY, dwXSize, dwYSize, dwXCountChars, dwYCountChars uint32
    dwFillAttribute uint32
    dwFlags uint32
    wShowWindow uint16
    cbReserved2 uint16
    lpReserved2 *byte
    hStdInput, hStdOutput, hStdError uintptr
}
type PROCESS_INFORMATION struct { hProcess, hThread uintptr; dwProcessId, dwThreadId uint32 }
type CHOOSECOLOR struct { lStructSize uint32; hwndOwner uintptr; hInstance uintptr; rgbResult uint32; lpCustColors uintptr; Flags uint32; lCustData uintptr; lpfnHook uintptr; lpTemplateName *uint16 }
type OPENFILENAME struct {
    lStructSize uint32; hwndOwner uintptr; hInstance uintptr; lpstrFilter *uint16; lpstrCustomFilter *uint16; nMaxCustFilter uint32; nFilterIndex uint32; lpstrFile *uint16; nMaxFile uint32; lpstrFileTitle *uint16; nMaxFileTitle uint32; lpstrInitialDir *uint16; lpstrTitle *uint16; Flags uint32; nFileOffset uint16; nFileExtension uint16; lpstrDefExt *uint16; lCustData uintptr; lpfnHook uintptr; lpTemplateName *uint16; pvReserved uintptr; dwReserved uint32; FlagsEx uint32
}

type Item struct { Path string; Skin string; Display string }
type Custom struct { Color string `json:"color,omitempty"`; Logo string `json:"logo,omitempty"` }

type App struct {
    hwnd uintptr
    onBtn, offBtn, customBtn, confirmBtn, cancelBtn uintptr
    status uintptr
    selectedCommand int
    running map[int]uintptr
    customHWND uintptr
    list uintptr
    items []Item
    selected int
    color, logo string
    colorLabel, logoLabel, counterLabel, terminal uintptr
    loadedCount, totalCount int
}

var app = &App{selected: -1, running: map[int]uintptr{}}
var mainClass, customClass *uint16

// Customizer item loading is performed off the UI thread. The UI thread only
// creates controls and handles Windows messages, so opening the customizer
// can never block the message loop on disk I/O or JSON parsing.
var itemsMu sync.Mutex
var pendingItems []Item
type ItemProgress struct { Item Item; Index, Total int }
var progressMu sync.Mutex
var progressQueue []ItemProgress
var logMu sync.Mutex
var logFilePath string

func initLog() {
    home, _ := os.UserHomeDir()
    dir := filepath.Join(home, "Documents", "Rainmeter")
    _ = os.MkdirAll(dir, 0755)
    logFilePath = filepath.Join(dir, "Honeycomb-Control-Center.log")
    f, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
    if err == nil {
        f.WriteString("\r\n========== Honeycomb Control Center START =========\r\n")
        f.Close()
    }
}

func logf(format string, args ...interface{}) {
    logMu.Lock()
    defer logMu.Unlock()
    if logFilePath == "" { return }
    f, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
    if err != nil { return }
    f.WriteString(fmt.Sprintf("[%s] %s\r\n", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...)))
    f.Close()
}

func wstr(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func module() uintptr { r, _, _ := procGetModuleHandle.Call(0); return r }
func font() uintptr { r, _, _ := procGetStockObject.Call(DEFAULT_GUI_FONT); return r }
func setText(hwnd uintptr, s string) { procSetWindowText.Call(hwnd, uintptr(unsafe.Pointer(wstr(s)))) }
func rgb(r,g,b byte) uint32 { return uint32(r)|uint32(g)<<8|uint32(b)<<16 }

func create(parent uintptr, class, text string, style uint32, x,y,w,h,id int) uintptr {
    r, _, _ := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(wstr(class))), uintptr(unsafe.Pointer(wstr(text))), uintptr(style), uintptr(x),uintptr(y),uintptr(w),uintptr(h),parent,uintptr(id),module(),0)
    if r != 0 { procSendMessage.Call(r, WM_SETFONT, font(), 1) }
    return r
}

func register(class *uint16, proc uintptr) {
    cur, _, _ := procLoadCursor.Call(0, 32512) // IDC_ARROW
    wc := WNDCLASSEX{cbSize:uint32(unsafe.Sizeof(WNDCLASSEX{})), style:0x0002|0x0001, lpfnWndProc:proc, hInstance:module(), hCursor:cur, lpszClassName:class}
    procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
}

func mainWndProc(hwnd uintptr, msg uint32, wp, lp uintptr) uintptr {
    switch msg {
    case WM_CREATE:
        app.hwnd = hwnd
        buildMain(hwnd)
        return 0
    case WM_COMMAND:
        id := int(wp & 0xffff)
        code := uint32((wp>>16)&0xffff)
        if code == BN_CLICKED { handleMain(id) }
        return 0
    case WM_CTLCOLORSTATIC:
        hdc := wp
        // Readable text on the normal Windows background.
        gdi32.NewProc("SetTextColor").Call(hdc, uintptr(rgb(25,25,28)))
        gdi32.NewProc("SetBkMode").Call(hdc, 1)
        b,_,_ := procGetSysColorBrush.Call(COLOR_WINDOW)
        return b
    case WM_PROCESS_DONE:
        command := int(wp)
        code := uint32(lp)
        if h := app.running[command]; h != 0 { procCloseHandle.Call(h); delete(app.running, command) }
        if code == 0 { setText(app.status, "PowerShell operation completed successfully.") } else { setText(app.status, fmt.Sprintf("PowerShell finished with exit code %d.", code)) }
        updateButtons()
        return 0
    case WM_FORCE_FOREGROUND:
        procShowWindow.Call(app.hwnd, SW_SHOW)
        procShowWindow.Call(app.hwnd, 9) // SW_RESTORE
        procBringToTop.Call(app.hwnd)
        procSetForeground.Call(app.hwnd)
        procSetActiveWindow.Call(app.hwnd)
        logf("Controller window brought to foreground")
        return 0
    case WM_SETCURSOR:
        cur,_,_ := procLoadCursor.Call(0,32512)
        procSetCursor.Call(cur)
        return 1
    case WM_CLOSE:
        procDestroyWindow.Call(hwnd)
        return 0
    case WM_DESTROY:
        procPostQuitMessage.Call(0)
        return 0
    }
    r,_,_ := procDefWindowProc.Call(hwnd,uintptr(msg),wp,lp); return r
}

func customWndProc(hwnd uintptr,msg uint32,wp,lp uintptr) uintptr {
    switch msg {
    case WM_CREATE:
        customBuild(hwnd); return 0
    case WM_COMMAND:
        id:=int(wp&0xffff); code:=uint32((wp>>16)&0xffff)
        if code==BN_CLICKED { handleCustom(id) }
        if code==LBN_SELCHANGE && id==2001 { selectItem() }
        return 0
    case WM_ITEMS_TOTAL:
        app.totalCount = int(wp)
        logf("Customizer total discovered: %d", app.totalCount)
        app.loadedCount = 0
        if app.counterLabel != 0 {
            setText(app.counterLabel, fmt.Sprintf("0/%d Desktop items loaded", app.totalCount))
        }
        appendTerminal(fmt.Sprintf("Honeycomb Desktop scan started... 0/%d", app.totalCount))
        return 0
    case WM_ITEM_PROGRESS:
        progressMu.Lock()
        var pr ItemProgress
        if len(progressQueue) > 0 {
            pr = progressQueue[0]
            progressQueue = progressQueue[1:]
        }
        progressMu.Unlock()
        if pr.Item.Display == "" { return 0 }
        app.items = append(app.items, pr.Item)
        logf("Customizer item %d/%d: %s", pr.Index, pr.Total, pr.Item.Display)
        app.loadedCount = pr.Index
        procSendMessage.Call(app.list, LB_ADDSTRING, 0, uintptr(unsafe.Pointer(wstr(pr.Item.Display))))
        appendTerminal(fmt.Sprintf("[%02d/%02d] %s", pr.Index, pr.Total, pr.Item.Display))
        if app.counterLabel != 0 { setText(app.counterLabel, fmt.Sprintf("%d/%d Desktop items loaded", pr.Index, pr.Total)) }
        if app.totalCount > 0 && pr.Index == app.totalCount {
            setText(app.counterLabel, fmt.Sprintf("%d/%d Desktop items loaded — COMPLETE", pr.Total, pr.Total))
        }
        return 0
    case WM_ITEMS_LOADED:
        logf("Customizer item loading complete: %d items", len(app.items))
        if len(app.items) > 0 {
            procSendMessage.Call(app.list, LB_SETCURSEL, 0, 0)
            app.selected = 0
            loadCustom(app.items[0])
            setText(app.counterLabel, fmt.Sprintf("%d/%d Desktop items loaded — COMPLETE", len(app.items), app.totalCount))
            appendTerminal(fmt.Sprintf("[100%%] Desktop item loading COMPLETE — %d items.", len(app.items)))
        } else {
            setText(app.counterLabel, "0/0 Desktop items loaded")
            appendTerminal("[100%] No Desktop item mappings were found.")
        }
        return 0
    case WM_CTLCOLOREDIT:
        hdc := wp
        gdi32.NewProc("SetTextColor").Call(hdc, uintptr(rgb(90, 255, 120)))
        gdi32.NewProc("SetBkColor").Call(hdc, uintptr(rgb(12, 14, 16)))
        b,_,_ := procGetStockObject.Call(BLACK_BRUSH)
        return b
    case WM_SETCURSOR:
        cur,_,_:=procLoadCursor.Call(0,32512); procSetCursor.Call(cur); return 1
    case WM_CLOSE:
        procDestroyWindow.Call(hwnd); app.customHWND=0; return 0
    }
    r,_,_:=procDefWindowProc.Call(hwnd,uintptr(msg),wp,lp); return r
}

func buildMain(hwnd uintptr) {
    create(hwnd,"STATIC","HONEYCOMB",WS_CHILD|WS_VISIBLE|SS_LEFT,30,25,420,32,0)
    create(hwnd,"STATIC","Desktop Controller",WS_CHILD|WS_VISIBLE|SS_LEFT,30,57,420,28,0)
    // Standard Windows BUTTON controls: native hover, pressed state, keyboard focus, arrow cursor.
    app.onBtn=create(hwnd,"BUTTON","Honeycomb Desktop",WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON,30,105,400,55,1001)
    app.offBtn=create(hwnd,"BUTTON","Windows Desktop",WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON,30,175,400,55,1002)
    app.customBtn=create(hwnd,"BUTTON","Customize Desktop",WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON,30,245,400,55,1003)
    app.confirmBtn=create(hwnd,"BUTTON","Confirm",WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_DEFPUSHBUTTON,125,320,105,42,1005)
    app.cancelBtn=create(hwnd,"BUTTON","Cancel",WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON,245,320,105,42,1006)
    app.status=create(hwnd,"STATIC","Select an action, then press Confirm.",WS_CHILD|WS_VISIBLE|SS_LEFT,30,385,400,35,1004)
    show(app.confirmBtn,false); show(app.cancelBtn,false)
}

func show(hwnd uintptr, yes bool) { if hwnd==0{return}; if yes {procShowWindow.Call(hwnd,SW_SHOW)} else {procShowWindow.Call(hwnd,0)} }
func enable(hwnd uintptr, yes bool) {
    if hwnd==0{return}
    // EnableWindow is not declared above; resolve once here.
    user32.NewProc("EnableWindow").Call(hwnd, bval(yes))
}
func bval(v bool) uintptr { if v{return 1};return 0 }

func updateButtons() {
    // Same command cannot be launched twice. OFF remains available while ON watcher is running,
    // because OFF is the mechanism that stops the watcher in the existing MVP.
    enable(app.onBtn, app.running[1001]==0)
    enable(app.offBtn, app.running[1002]==0)
    enable(app.customBtn, true)
    if app.running[1001]!=0 || app.running[1002]!=0 {
        setText(app.status, "PowerShell is running. You can minimize this window; the script works independently.")
    }
}

func selectMain(id int) {
    if id==1001 || id==1002 {
        app.selectedCommand=id
        show(app.confirmBtn,true); show(app.cancelBtn,true)
        if id==1001 {setText(app.status,"Honeycomb Desktop selected. Press Confirm to run.")} else {setText(app.status,"Windows Desktop selected. Press Confirm to run.")}
        return
    }
    if id==1003 { app.selectedCommand=0; show(app.confirmBtn,false);show(app.cancelBtn,false);openCustomizer() }
}
func clearSelection(){app.selectedCommand=0;show(app.confirmBtn,false);show(app.cancelBtn,false)}

func handleMain(id int) {
    switch id {
    case 1001,1002: selectMain(id)
    case 1003: openCustomizer()
    case 1005:
        cmd:=app.selectedCommand
        if cmd!=1001 && cmd!=1002{return}
        if app.running[cmd]!=0 {setText(app.status,"That PowerShell operation is already running.");return}
        clearSelection()
        home,_:=os.UserHomeDir(); scripts:=filepath.Join(home,"Documents","Rainmeter","scripts")
        if cmd==1001 {runPS(filepath.Join(scripts,"Honeycomb-Desktop-ON.ps1"),cmd)} else {runPS(filepath.Join(scripts,"Honeycomb-Desktop-OFF.ps1"),cmd)}
    case 1006:
        clearSelection();setText(app.status,"Cancelled. Select an action, then press Confirm.")
    }
}

func runPS(script string, command int) {
    if _,err:=os.Stat(script);err!=nil {msg("Script not found:\n"+script,"Honeycomb",true);return}
    home,_:=os.UserHomeDir()
    ps:=filepath.Join(os.Getenv("WINDIR"),"System32","WindowsPowerShell","v1.0","powershell.exe")
    if _,err:=os.Stat(ps);err!=nil {ps="powershell.exe"}
    line:=fmt.Sprintf(`"%s" -NoProfile -ExecutionPolicy Bypass -File "%s"`,ps,script)
    cmd,_:=syscall.UTF16FromString(line)
    var si STARTUPINFO; si.cb=uint32(unsafe.Sizeof(si))
    var pi PROCESS_INFORMATION
    wd:=filepath.Join(home,"Documents","Rainmeter","scripts"); wdp,_:=syscall.UTF16PtrFromString(wd); appName,_:=syscall.UTF16PtrFromString(ps)
    r,_,e:=procCreateProcess.Call(uintptr(unsafe.Pointer(appName)),uintptr(unsafe.Pointer(&cmd[0])),0,0,0,CREATE_NEW_CONSOLE,0,uintptr(unsafe.Pointer(wdp)),uintptr(unsafe.Pointer(&si)),uintptr(unsafe.Pointer(&pi)))
    if r==0 {msg("Could not open PowerShell.\n\n"+e.Error(),"Honeycomb",true);return}
    procCloseHandle.Call(pi.hThread)
    app.running[command]=pi.hProcess
    if command==1001 {setText(app.status,"Honeycomb Desktop PowerShell started. The terminal contains the live script output.")} else {setText(app.status,"Windows Desktop PowerShell started. The terminal contains the live script output.")}
    updateButtons()
    // The UI thread never waits. A worker waits on the child process and posts only a tiny completion message.
    go func(h uintptr, c int){
        r,_,_:=procWaitForSingle.Call(h,0xFFFFFFFF)
        if r==0 {var code uint32;procGetExitCode.Call(h,uintptr(unsafe.Pointer(&code)));procPostMessage.Call(app.hwnd,WM_PROCESS_DONE,uintptr(c),uintptr(code))}
    }(pi.hProcess,command)
    // Minimize only after the process has been successfully created. This never blocks the UI.
    procShowWindow.Call(app.hwnd,SW_MINIMIZE)
}

func msg(text,title string,isErr bool){f:=uint32(MB_OK|MB_ICONINFORMATION);if isErr{f=MB_OK|MB_ICONERROR};procMessageBox.Call(app.hwnd,uintptr(unsafe.Pointer(wstr(text))),uintptr(unsafe.Pointer(wstr(title))),uintptr(f))}

func openCustomizer(){
    logf("OpenCustomizer requested")
    if app.customHWND!=0 {
        procShowWindow.Call(app.customHWND,SW_SHOW)
        procSetFocus.Call(app.customHWND)
        return
    }
    app.items=nil
    app.selected=-1
    app.loadedCount=0
    app.totalCount=0
    progressMu.Lock(); progressQueue=nil; progressMu.Unlock()
    h,_,_:=procCreateWindowEx.Call(0,uintptr(unsafe.Pointer(customClass)),uintptr(unsafe.Pointer(wstr("Honeycomb Customizer"))),uintptr(WS_OVERLAPPEDWINDOW),120,70,850,680,0,0,module(),0)
    if h==0 { msg("Could not create the Honeycomb Customizer window.","Honeycomb",true); return }
    app.customHWND=h
    logf("Customizer window created: hwnd=%d", h)
    procShowWindow.Call(h,SW_SHOW)
    procSetFocus.Call(h)

    go func(target uintptr){
        loaded := loadItems()
        procPostMessage.Call(target,WM_ITEMS_TOTAL,uintptr(len(loaded)),0)
        for i,it := range loaded {
            progressMu.Lock()
            progressQueue=append(progressQueue,ItemProgress{Item:it,Index:i+1,Total:len(loaded)})
            progressMu.Unlock()
            procPostMessage.Call(target,WM_ITEM_PROGRESS,0,0)
        }
        procPostMessage.Call(target,WM_ITEMS_LOADED,0,0)
    }(h)
}

func customBuild(hwnd uintptr){
    create(hwnd,"STATIC","Customize Desktop Item",WS_CHILD|WS_VISIBLE|SS_LEFT,25,20,790,30,0)
    // Left: the actual selectable Desktop item list. Items are inserted one at a time as the loader discovers them.
    app.list=create(hwnd,"LISTBOX","",WS_CHILD|WS_VISIBLE|WS_BORDER|WS_VSCROLL|LBS_NOTIFY|LBS_NOINTEGRALHEIGHT,25,60,330,500,2001)

    // Right: terminal-style live loading output.
    app.counterLabel=create(hwnd,"STATIC","0/? Desktop items loaded",WS_CHILD|WS_VISIBLE|SS_LEFT,380,60,400,28,2010)
    app.terminal=create(hwnd,"EDIT","[Honeycomb] Waiting for Desktop scan...\r\n",WS_CHILD|WS_VISIBLE|WS_BORDER|ES_MULTILINE|ES_AUTOVSCROLL|ES_AUTOHSCROLL|ES_READONLY|ES_NOHIDESEL,380,95,430,255,2011)
    if app.terminal!=0 { f,_,_:=procGetStockObject.Call(ANSI_FIXED_FONT); procSendMessage.Call(app.terminal,WM_SETFONT,f,1) }

    create(hwnd,"STATIC","Selected item",WS_CHILD|WS_VISIBLE|SS_LEFT,380,365,170,25,2012)
    app.colorLabel=create(hwnd,"STATIC","Hex color: Default",WS_CHILD|WS_VISIBLE,380,395,400,28,2003)
    create(hwnd,"BUTTON","Choose Color",WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON,380,430,190,42,2004)
    app.logoLabel=create(hwnd,"STATIC","Logo: Windows icon",WS_CHILD|WS_VISIBLE,585,395,225,28,2005)
    create(hwnd,"BUTTON","Upload Logo",WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON,585,430,225,42,2006)
    create(hwnd,"BUTTON","Apply",WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_DEFPUSHBUTTON,485,495,110,42,2007)
    create(hwnd,"BUTTON","Reset",WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON,610,495,110,42,2008)
    create(hwnd,"STATIC","Changes apply only to the selected Honeycomb tile.",WS_CHILD|WS_VISIBLE|SS_LEFT,380,550,430,45,2009)
}

func appendTerminal(line string){
    if app.terminal==0{return}
    text:=line+"\r\n"
    procSendMessage.Call(app.terminal,EM_SETSEL,uintptr(^uint(0)>>1),uintptr(^uint(0)>>1))
    procSendMessage.Call(app.terminal,EM_REPLACESEL,0,uintptr(unsafe.Pointer(wstr(text))))
    // Keep the latest progress visible.
    procSendMessage.Call(app.terminal,EM_SETSEL,uintptr(^uint(0)>>1),uintptr(^uint(0)>>1))
}

func handleCustom(id int){switch id{case 2004:chooseColor();case 2006:chooseLogo();case 2007:applyCustomization(false);case 2008:applyCustomization(true)}}
func selectItem(){r,_,_:=procSendMessage.Call(app.list,LB_GETCURSEL,0,0);app.selected=int(r);logf("Customizer selection changed: index=%d total=%d", app.selected, len(app.items));if app.selected>=0&&app.selected<len(app.items){loadCustom(app.items[app.selected])}}
func refreshList(){if app.list==0{return};procSendMessage.Call(app.list,LB_RESETCONTENT,0,0);for _,it:=range app.items{procSendMessage.Call(app.list,LB_ADDSTRING,0,uintptr(unsafe.Pointer(wstr(it.Display))))}}
func loadItems()[]Item{
    home,_:=os.UserHomeDir()
    root:=filepath.Join(home,"Documents","Rainmeter","Skins","Honeycomb","AutoGenerated")

    // Prefer the current controller mapping, but do not depend on it. The working
    // desktop engine can have the mapping in either of the historical locations,
    // and older setups may only have the generated tile INIs themselves.
    candidates:=[]string{
        filepath.Join(root,".ControllerState","items.json"),
        filepath.Join(root,"items.json"),
        filepath.Join(home,"Documents","Rainmeter","scripts",".ControllerState","items.json"),
    }

    byPath:=map[string]string{}
    for _,p:=range candidates{
        b,e:=os.ReadFile(p)
        if e!=nil || len(b)==0 { continue }

        // Current mapping format: { "source path": "Skin_Name" }
        var current map[string]string
        if json.Unmarshal(b,&current)==nil && len(current)>0 {
            for source,skin:=range current {
                if source!="" && skin!="" { byPath[strings.ToLower(source)]=skin }
            }
            if len(byPath)>0 { break }
        }

        // Older mapping format: { "source path": {"SkinName":"..."} }
        var legacy map[string]struct{ SkinName string `json:"SkinName"` }
        if json.Unmarshal(b,&legacy)==nil {
            for source,v:=range legacy {
                if source!="" && v.SkinName!="" { byPath[strings.ToLower(source)]=v.SkinName }
            }
        }
    }

    // Fallback / reconciliation source: the generated Honeycomb INIs contain
    // Metadata.SourcePath. This makes the Customizer independent of whether the
    // watcher has written items.json yet, and matches the actual tiles on screen.
    if entries,e:=os.ReadDir(root); e==nil {
        for _,entry:=range entries {
            if !entry.IsDir() || strings.HasPrefix(entry.Name(),".") || entry.Name()=="_Controller" { continue }
            skin:=entry.Name()
            ini:=filepath.Join(root,skin,skin+".ini")
            b,e:=os.ReadFile(ini); if e!=nil { continue }
            source:=""
            for _,line:=range strings.Split(string(b),"\n") {
                t:=strings.TrimSpace(strings.TrimPrefix(line,"\ufeff"))
                if strings.HasPrefix(strings.ToLower(t),"sourcepath=") {
                    source=strings.TrimSpace(strings.SplitN(t,"=",2)[1]); break
                }
            }
            if source!="" {
                key:=strings.ToLower(source)
                if _,ok:=byPath[key]; !ok { byPath[key]=skin }
            }
        }
    }

    out:=make([]Item,0,len(byPath))
    for p,s:=range byPath {
        out=append(out,Item{Path:p,Skin:s,Display:displayName(p,s)})
    }
    sort.Slice(out,func(i,j int)bool{return strings.ToLower(out[i].Display)<strings.ToLower(out[j].Display)})
    return out
}
func displayName(path,skin string)string{if strings.HasPrefix(path,"::"){return skin};b:=filepath.Base(path);b=strings.TrimSuffix(b,filepath.Ext(b));if b==""{return skin};return b}
func customPath()string{home,_:=os.UserHomeDir();p:=filepath.Join(home,"Documents","Rainmeter","Skins","Honeycomb","AutoGenerated",".ControllerState","customizations.json");_ = os.MkdirAll(filepath.Dir(p),0755);return p}
func loadCustom(item Item)Custom{var m map[string]Custom;b,_:=os.ReadFile(customPath());_ = json.Unmarshal(b,&m);c:=m[item.Skin];app.color=c.Color;app.logo=c.Logo;if app.colorLabel!=0{if c.Color==""{setText(app.colorLabel,"Hex color: Default")}else{setText(app.colorLabel,"Hex color: "+c.Color)}};if app.logoLabel!=0{if c.Logo==""{setText(app.logoLabel,"Logo: Windows icon")}else{setText(app.logoLabel,"Logo: "+c.Logo)}};return c}
func saveCustom(item Item,c Custom)error{var m map[string]Custom;b,_:=os.ReadFile(customPath());_ = json.Unmarshal(b,&m);if m==nil{m=map[string]Custom{}};if c.Color==""&&c.Logo==""{delete(m,item.Skin)}else{m[item.Skin]=c};out,_:=json.MarshalIndent(m,"","  ");return os.WriteFile(customPath(),out,0644)}
func chooseColor(){var cust [16]uint32;cc:=CHOOSECOLOR{lStructSize:uint32(unsafe.Sizeof(CHOOSECOLOR{})),hwndOwner:app.customHWND,lpCustColors:uintptr(unsafe.Pointer(&cust[0])),Flags:0x00000001|0x00000002};r,_,_:=procChooseColor.Call(uintptr(unsafe.Pointer(&cc)));if r!=0{v:=cc.rgbResult;app.color=fmt.Sprintf("#%02X%02X%02X",v&0xff,(v>>8)&0xff,(v>>16)&0xff);setText(app.colorLabel,"Hex color: "+app.color)}}
func chooseLogo(){buf:=make([]uint16,1024);filter:=wstr("Image Files\x00*.png;*.jpg;*.jpeg;*.ico;*.webp\x00All Files\x00*.*\x00\x00");of:=OPENFILENAME{lStructSize:uint32(unsafe.Sizeof(OPENFILENAME{})),hwndOwner:app.customHWND,lpstrFilter:filter,nFilterIndex:1,lpstrFile:&buf[0],nMaxFile:uint32(len(buf)),Flags:OFN_FILEMUSTEXIST|OFN_PATHMUSTEXIST|OFN_EXPLORER|OFN_HIDEREADONLY};r,_,_:=procGetOpenFileName.Call(uintptr(unsafe.Pointer(&of)));if r==0{return};src:=syscall.UTF16ToString(buf);if app.selected<0{return};item:=app.items[app.selected];home,_:=os.UserHomeDir();dir:=filepath.Join(home,"Documents","Rainmeter","Skins","Honeycomb","@Resources","CustomIcons");_ = os.MkdirAll(dir,0755);dst:=filepath.Join(dir,item.Skin+strings.ToLower(filepath.Ext(src)));if err:=copyFile(src,dst);err!=nil{msg(err.Error(),"Honeycomb",true);return};app.logo=filepath.Base(dst);setText(app.logoLabel,"Logo: "+app.logo)}
func applyCustomization(reset bool){if app.selected<0||app.selected>=len(app.items){msg("Select a Desktop item first.","Honeycomb",true);return};item:=app.items[app.selected];c:=Custom{};if !reset{c=Custom{Color:app.color,Logo:app.logo}}else{app.color="";app.logo="";setText(app.colorLabel,"Hex color: Default");setText(app.logoLabel,"Logo: Windows icon")};if err:=saveCustom(item,c);err!=nil{msg(err.Error(),"Honeycomb",true);return};if err:=patchTile(item,c);err!=nil{msg(err.Error(),"Honeycomb",true);return};if err:=refreshTile(item.Skin);err!=nil{msg("Customization saved, but Rainmeter could not be refreshed:\n"+err.Error(),"Honeycomb",true);return};if reset{msg("Customization reset for "+item.Display,"Honeycomb",false)}else{msg("Customization applied to "+item.Display,"Honeycomb",false)}}
func patchTile(item Item,c Custom)error{home,_:=os.UserHomeDir();ini:=filepath.Join(home,"Documents","Rainmeter","Skins","Honeycomb","AutoGenerated",item.Skin,item.Skin+".ini");b,err:=os.ReadFile(ini);if err!=nil{return err};lines:=strings.Split(string(b),"\n");inHex,inIcon:=false,false;for i,l:=range lines{t:=strings.TrimSpace(l);if strings.HasPrefix(t,"["){inHex=t=="[MeterHex]";inIcon=t=="[MeterIcon]";continue};if inHex&&strings.HasPrefix(strings.ToLower(t),"imagetint="){if c.Color==""{lines[i]=""}else{lines[i]="ImageTint="+c.Color}};if inIcon&&strings.HasPrefix(strings.ToLower(t),"imagename="){if c.Logo==""{lines[i]="ImageName=#CURRENTPATH#icon.png"}else{lines[i]="ImageName=#@#CustomIcons\\"+c.Logo}}};if c.Color!=""{found:=false;for _,l:=range lines{if strings.HasPrefix(strings.ToLower(strings.TrimSpace(l)),"imagetint="){found=true;break}};if !found{for i,l:=range lines{if strings.TrimSpace(l)=="[MeterHex]"{lines=append(lines[:i+1],append([]string{"ImageTint="+c.Color},lines[i+1:]...)...);break}}}};return os.WriteFile(ini,[]byte(strings.Join(lines,"\n")),0644)}
func copyFile(src,dst string)error{in,e:=os.Open(src);if e!=nil{return e};defer in.Close();out,e:=os.Create(dst);if e!=nil{return e};defer out.Close();_,e=io.Copy(out,in);return e}
func refreshTile(skin string)error{home,_:=os.UserHomeDir();rain:=filepath.Join(home,"AppData","Roaming","Rainmeter","Rainmeter.exe");if _,e:=os.Stat(rain);e!=nil{rain=filepath.Join(os.Getenv("ProgramFiles"),"Rainmeter","Rainmeter.exe")};if _,e:=os.Stat(rain);e!=nil{return fmt.Errorf("Rainmeter.exe not found")};args:=fmt.Sprintf(`!Refresh "Honeycomb\AutoGenerated\%s"`,skin);r,_,e:=shell32.NewProc("ShellExecuteW").Call(0,uintptr(unsafe.Pointer(wstr("open"))),uintptr(unsafe.Pointer(wstr(rain))),uintptr(unsafe.Pointer(wstr(args))),0,SW_SHOW);if r<=32{return e};return nil}

func launchDebugConsole() {
    if logFilePath == "" { return }
    ps := filepath.Join(os.Getenv("WINDIR"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
    if _, err := os.Stat(ps); err != nil { ps = "powershell.exe" }
    safe := strings.ReplaceAll(logFilePath, "'", "''")
    command := fmt.Sprintf("$p='%s'; Write-Host '=== Honeycomb Control Center Debug Console ==='; Write-Host ('Log: ' + $p); Write-Host ''; Get-Content -LiteralPath $p -Wait", safe)
    line := fmt.Sprintf(`"%s" -NoLogo -NoProfile -ExecutionPolicy Bypass -Command "%s"`, ps, strings.ReplaceAll(command, `"`, `\"`))
    cmd, _ := syscall.UTF16FromString(line)
    var si STARTUPINFO
    si.cb = uint32(unsafe.Sizeof(si))
    var pi PROCESS_INFORMATION
    r, _, e := procCreateProcess.Call(0, uintptr(unsafe.Pointer(&cmd[0])), 0, 0, 0, CREATE_NEW_CONSOLE, 0, 0, uintptr(unsafe.Pointer(&si)), uintptr(unsafe.Pointer(&pi)))
    if r == 0 {
        logf("DEBUG CONSOLE launch failed: %v", e)
        return
    }
    procCloseHandle.Call(pi.hThread)
    procCloseHandle.Call(pi.hProcess)
    logf("DEBUG CONSOLE launched, PID=%d", pi.dwProcessId)
}

func main(){
    initLog()
    logf("Process started PID=%d", os.Getpid())
    mainClass=wstr("HoneycombControlCenterV6");customClass=wstr("HoneycombCustomizerV6")
    register(mainClass,syscall.NewCallback(mainWndProc));register(customClass,syscall.NewCallback(customWndProc))
    h,_,_:=procCreateWindowEx.Call(0,uintptr(unsafe.Pointer(mainClass)),uintptr(unsafe.Pointer(wstr("Honeycomb Control Center"))),uintptr(WS_OVERLAPPEDWINDOW),250,180,500,470,0,0,module(),0)
    if h==0{return}
    app.hwnd=h
    procShowWindow.Call(h,SW_SHOW)
    procBringToTop.Call(h)
    procSetForeground.Call(h)
    logf("Main controller created hwnd=%d", h)
    launchDebugConsole()
    go func(){ time.Sleep(250*time.Millisecond); procPostMessage.Call(h, WM_FORCE_FOREGROUND, 0, 0) }()
    var m struct{hwnd uintptr;msg uint32;wParam,lParam uintptr;time uint32;pt POINT}
    for {r,_,_:=procGetMessage.Call(uintptr(unsafe.Pointer(&m)),0,0,0);if int32(r)<=0{break};procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)));procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))}
}
