package main

import (
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

const (
	idPasswordVisibility = 1006
	emGetSel             = 0x00B0
	emSetSel             = 0x00B1
	emSetPasswordChar    = 0x00CC
	wmSetText            = 0x000C
)

var (
	dialogPasswordVisible          bool
	dialogPasswordVisibilityButton uintptr
)

func askAnyDeskID() (string, error) {
	m := currentMessages()
	return showInputDialog(
		modeAnyDeskID,
		m.connectTitle,
		m.connectField,
		m.connectDescription,
		"",
		false,
		m.connectButton,
	)
}

func askPassword() (string, error) {
	m := currentMessages()
	return showInputDialog(
		modePassword,
		m.setupTitle,
		m.setupPassword,
		m.setupDescription,
		"",
		true,
		m.saveButton,
	)
}

func askNewPassword() (string, error) {
	m := currentMessages()
	return showInputDialog(
		modePassword,
		m.changePasswordTitle,
		m.setupPassword,
		m.changePasswordDescription,
		password,
		true,
		m.saveButton,
	)
}

func askAISettings(provider, existingKey, existingModel string) (string, string, error) {
	if dialogActive {
		return "", "", errCancelled
	}
	dialogActive = true
	defer func() { dialogActive = false }()

	m := currentMessages()
	className, _ := syscall.UTF16PtrFromString("QuickAnydeskConnectOpenRouterDialog")
	dialogProvider = provider
	titleW, _ := syscall.UTF16PtrFromString(fmt.Sprintf(m.aiSettingsTitle, provider))
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   syscall.NewCallback(dialogWindowProc),
		hInstance:     hInstance,
		hbrBackground: dialogBgBrush,
		lpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	width, height := int32(520), int32(330)
	if provider == openAI {
		height += 112
	}
	screenW, _, _ := procGetSystemMetrics.Call(0)
	screenH, _, _ := procGetSystemMetrics.Call(1)
	x := (int32(screenW) - width) / 2
	y := (int32(screenH) - height) / 2
	dialogWindow, _, _ = procCreateWindowExW.Call(
		WS_EX_TOPMOST, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(titleW)),
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, 0, hInstance, 0,
	)
	if dialogWindow == 0 {
		return "", "", fmt.Errorf("%s", m.errDialogCreate)
	}

	font, _, _ := procGetStockObject.Call(DEFAULT_GUI_FONT)
	staticClass, _ := syscall.UTF16PtrFromString("STATIC")
	editClass, _ := syscall.UTF16PtrFromString("EDIT")
	buttonClass, _ := syscall.UTF16PtrFromString("BUTTON")

	createStatic := func(text string, x, y, w, h uintptr) uintptr {
		t, _ := syscall.UTF16PtrFromString(text)
		hwnd, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(staticClass)), uintptr(unsafe.Pointer(t)), WS_CHILD|WS_VISIBLE, x, y, w, h, dialogWindow, 0, hInstance, 0)
		setFont(hwnd, font)
		return hwnd
	}
	createStatic(m.apiKeyDescription, 24, 18, 455, 36)
	createStatic(m.apiKeyLabel, 24, 62, 455, 20)

	keyW, _ := syscall.UTF16PtrFromString(existingKey)
	dialogEdit, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(editClass)), uintptr(unsafe.Pointer(keyW)), WS_CHILD|WS_VISIBLE|WS_TABSTOP|WS_BORDER|ES_AUTOHSCROLL|ES_PASSWORD, 24, 84, 455, 28, dialogWindow, ID_EDIT, hInstance, 0)
	setFont(dialogEdit, font)

	linkW, _ := syscall.UTF16PtrFromString(fmt.Sprintf(m.apiKeysLink, provider))
	linkBtn, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(buttonClass)), uintptr(unsafe.Pointer(linkW)), WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON, 24, 120, 240, 28, dialogWindow, ID_PROVIDER_KEYS_LINK, hInstance, 0)
	setFont(linkBtn, font)

	buttonY := uintptr(232)
	if provider == openAI {
		createStatic(aiLabel("모델 검색", "Search models"), 24, 156, 455, 20)
		search, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(editClass)), 0, WS_CHILD|WS_VISIBLE|WS_BORDER|WS_TABSTOP|ES_AUTOHSCROLL, 24, 178, 455, 26, dialogWindow, idModelSearch, hInstance, 0)
		setFont(search, font)
		createStatic(m.aiModelLabel, 24, 212, 455, 20)
		combo, _ := syscall.UTF16PtrFromString("COMBOBOX")
		dialogModelEdit, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(combo)), 0, WS_CHILD|WS_VISIBLE|WS_TABSTOP|0x00200000|3, 24, 234, 455, 180, dialogWindow, ID_MODEL_EDIT, hInstance, 0)
		setFont(dialogModelEdit, font)
		status := createStatic("", 24, 274, 455, 45)
		reloadText, _ := syscall.UTF16PtrFromString(aiLabel("목록 새로고침", "Reload models"))
		reload, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(buttonClass)), uintptr(unsafe.Pointer(reloadText)), WS_CHILD|WS_VISIBLE|WS_TABSTOP, 282, 120, 197, 28, dialogWindow, idReloadModels, hInstance, 0)
		setFont(reload, font)
		picker = &modelPicker{search: search, status: status, preferred: existingModel}
		picker.schedule()
		defer func() {
			if picker.cancel != nil {
				picker.cancel()
			}
			picker = nil
		}()
		buttonY = 329
	} else {
		createStatic(m.aiModelLabel, 24, 160, 455, 20)
		if existingModel == "" {
			existingModel = defaultOpenRouterModel
		}
		modelW, _ := syscall.UTF16PtrFromString(existingModel)
		dialogModelEdit, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(editClass)), uintptr(unsafe.Pointer(modelW)), WS_CHILD|WS_VISIBLE|WS_TABSTOP|WS_BORDER|ES_AUTOHSCROLL, 24, 182, 455, 28, dialogWindow, ID_MODEL_EDIT, hInstance, 0)
		setFont(dialogModelEdit, font)

	}
	okW, _ := syscall.UTF16PtrFromString(m.verifyButton)
	cancelW, _ := syscall.UTF16PtrFromString(m.cancelButton)
	okBtn, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(buttonClass)), uintptr(unsafe.Pointer(okW)), WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_DEFPUSHBUTTON, 309, buttonY, 80, 30, dialogWindow, ID_OK, hInstance, 0)
	setFont(okBtn, font)
	cancelBtn, _, _ := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(buttonClass)), uintptr(unsafe.Pointer(cancelW)), WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON, 399, buttonY, 80, 30, dialogWindow, ID_CANCEL, hInstance, 0)
	setFont(cancelBtn, font)

	dialogValue = ""
	dialogModelValue = ""
	dialogCancel = false
	dialogModeNow = modeAISettings
	procShowWindow.Call(dialogWindow, SW_SHOW)
	procUpdateWindow.Call(dialogWindow)
	procSetForegroundWindow.Call(dialogWindow)
	procSetFocus.Call(dialogEdit)

	var msg msg
	for dialogWindow != 0 {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			dialogCancel = true
			break
		}
		if msg.message == WM_KEYDOWN {
			switch msg.wParam {
			case VK_RETURN:
				submitDialog()
				continue
			case VK_ESCAPE:
				dialogCancel = true
				procDestroyWindow.Call(dialogWindow)
				dialogWindow = 0
				continue
			}
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	if dialogCancel || dialogValue == "" || dialogModelValue == "" {
		return "", "", errCancelled
	}
	return dialogValue, dialogModelValue, nil
}

func showInputDialog(mode dialogMode, title, fieldLabel, description, initialValue string, passwordField bool, okText string) (string, error) {
	if dialogActive {
		return "", errCancelled
	}
	dialogActive = true
	defer func() { dialogActive = false }()

	className, _ := syscall.UTF16PtrFromString("QuickAnydeskConnectInputDialog")
	titleW, _ := syscall.UTF16PtrFromString(title)
	hInstance, _, _ := procGetModuleHandleW.Call(0)

	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   syscall.NewCallback(dialogWindowProc),
		hInstance:     hInstance,
		hbrBackground: dialogBgBrush,
		lpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	width := int32(460)
	height := int32(225)

	screenW, _, _ := procGetSystemMetrics.Call(0)
	screenH, _, _ := procGetSystemMetrics.Call(1)
	x := (int32(screenW) - width) / 2
	y := (int32(screenH) - height) / 2

	dialogWindow, _, _ = procCreateWindowExW.Call(
		WS_EX_TOPMOST,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(titleW)),
		WS_OVERLAPPED|WS_CAPTION|WS_SYSMENU,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height),
		0, 0, hInstance, 0,
	)
	if dialogWindow == 0 {
		return "", fmt.Errorf("%s", currentMessages().errDialogCreate)
	}

	font, _, _ := procGetStockObject.Call(DEFAULT_GUI_FONT)

	staticClass, _ := syscall.UTF16PtrFromString("STATIC")
	descW, _ := syscall.UTF16PtrFromString(description)
	labelW, _ := syscall.UTF16PtrFromString(fieldLabel)

	desc, _, _ := procCreateWindowExW.Call(
		0, uintptr(unsafe.Pointer(staticClass)), uintptr(unsafe.Pointer(descW)),
		WS_CHILD|WS_VISIBLE, 24, 20, 400, 38, dialogWindow, 0, hInstance, 0,
	)
	setFont(desc, font)

	label, _, _ := procCreateWindowExW.Call(
		0, uintptr(unsafe.Pointer(staticClass)), uintptr(unsafe.Pointer(labelW)),
		WS_CHILD|WS_VISIBLE, 24, 66, 400, 20, dialogWindow, 0, hInstance, 0,
	)
	setFont(label, font)

	editStyle := uintptr(WS_CHILD | WS_VISIBLE | WS_TABSTOP | WS_BORDER | ES_AUTOHSCROLL)
	editWidth := uintptr(400)
	if passwordField {
		editStyle |= ES_PASSWORD
		editWidth = 312
	}

	editClass, _ := syscall.UTF16PtrFromString("EDIT")
	initialW, _ := syscall.UTF16PtrFromString(initialValue)
	dialogEdit, _, _ = procCreateWindowExW.Call(
		0, uintptr(unsafe.Pointer(editClass)), uintptr(unsafe.Pointer(initialW)),
		editStyle, 24, 90, editWidth, 28, dialogWindow, ID_EDIT, hInstance, 0,
	)
	setFont(dialogEdit, font)

	buttonClass, _ := syscall.UTF16PtrFromString("BUTTON")
	dialogPasswordVisibilityButton = 0
	dialogPasswordVisible = false
	if passwordField {
		dialogPasswordVisibilityButton, _, _ = procCreateWindowExW.Call(
			0, uintptr(unsafe.Pointer(buttonClass)), 0,
			WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON,
			340, 90, 84, 28, dialogWindow, idPasswordVisibility, hInstance, 0,
		)
		setFont(dialogPasswordVisibilityButton, font)
		procSendMessageW.Call(dialogEdit, emSetPasswordChar, uintptr('●'), 0)
		refreshPasswordVisibilityButton()
	}

	okW, _ := syscall.UTF16PtrFromString(okText)
	cancelW, _ := syscall.UTF16PtrFromString(currentMessages().cancelButton)

	okBtn, _, _ := procCreateWindowExW.Call(
		0, uintptr(unsafe.Pointer(buttonClass)), uintptr(unsafe.Pointer(okW)),
		WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_DEFPUSHBUTTON,
		254, 140, 80, 30, dialogWindow, ID_OK, hInstance, 0,
	)
	setFont(okBtn, font)

	cancelBtn, _, _ := procCreateWindowExW.Call(
		0, uintptr(unsafe.Pointer(buttonClass)), uintptr(unsafe.Pointer(cancelW)),
		WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON,
		344, 140, 80, 30, dialogWindow, ID_CANCEL, hInstance, 0,
	)
	setFont(cancelBtn, font)

	dialogValue = ""
	dialogCancel = false
	dialogModeNow = mode

	procShowWindow.Call(dialogWindow, SW_SHOW)
	procUpdateWindow.Call(dialogWindow)
	procSetForegroundWindow.Call(dialogWindow)
	procSetFocus.Call(dialogEdit)

	var m msg
	for dialogWindow != 0 {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			dialogCancel = true
			break
		}

		if m.message == WM_KEYDOWN {
			switch m.wParam {
			case VK_RETURN:
				submitDialog()
				continue
			case VK_ESCAPE:
				dialogCancel = true
				procDestroyWindow.Call(dialogWindow)
				dialogWindow = 0
				continue
			}
		}

		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	if dialogCancel || dialogValue == "" {
		return "", errCancelled
	}

	return dialogValue, nil
}

func setFont(hwnd, font uintptr) {
	if hwnd != 0 && font != 0 {
		procSendMessageW.Call(hwnd, WM_SETFONT, font, 1)
	}
}

func dialogWindowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case WM_CTLCOLORSTATIC:
		procSetBkMode.Call(wParam, TRANSPARENT)
		if dialogBgBrush != 0 {
			return dialogBgBrush
		}
		return 0

	case wmTimer:
		if wParam == modelTimer && picker != nil {
			picker.tick()
			return 0
		}
	case WM_COMMAND:
		id := uint16(wParam & 0xffff)
		switch id {
		case ID_EDIT:
			if picker != nil && wParam>>16 == editChanged {
				picker.schedule()
			}
		case idModelSearch:
			if picker != nil && wParam>>16 == editChanged {
				picker.filter()
			}
		case idReloadModels:
			if picker != nil {
				picker.schedule()
			}
		case ID_OK:
			submitDialog()
			return 0
		case idPasswordVisibility:
			togglePasswordVisibility()
			return 0
		case ID_PROVIDER_KEYS_LINK:
			openProviderKeysPage()
			return 0
		case ID_CANCEL:
			dialogCancel = true
			procDestroyWindow.Call(hwnd)
			dialogWindow = 0
			return 0
		}

	case WM_CLOSE:
		dialogCancel = true
		procDestroyWindow.Call(hwnd)
		dialogWindow = 0
		return 0

	case WM_DESTROY:
		dialogWindow = 0
		dialogPasswordVisibilityButton = 0
		dialogPasswordVisible = false
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

func togglePasswordVisibility() {
	if dialogEdit == 0 || dialogModeNow != modePassword {
		return
	}

	selection, _, _ := procSendMessageW.Call(dialogEdit, emGetSel, 0, 0)
	start := selection & 0xffff
	end := (selection >> 16) & 0xffff

	dialogPasswordVisible = !dialogPasswordVisible
	mask := uintptr('●')
	if dialogPasswordVisible {
		mask = 0
	}
	procSendMessageW.Call(dialogEdit, emSetPasswordChar, mask, 0)
	procSendMessageW.Call(dialogEdit, emSetSel, start, end)
	refreshPasswordVisibilityButton()
	procSetFocus.Call(dialogEdit)
}

func refreshPasswordVisibilityButton() {
	if dialogPasswordVisibilityButton == 0 {
		return
	}

	text := "👁 보기"
	if language == "en" {
		text = "👁 Show"
	}
	if dialogPasswordVisible {
		text = "👁 숨기기"
		if language == "en" {
			text = "👁 Hide"
		}
	}

	textW, _ := syscall.UTF16PtrFromString(text)
	procSendMessageW.Call(dialogPasswordVisibilityButton, wmSetText, 0, uintptr(unsafe.Pointer(textW)))
}

func submitDialog() {
	raw := getWindowText(dialogEdit)

	switch dialogModeNow {
	case modeAnyDeskID:
		value := normalizeID(raw)
		if !isAnyDeskID(value) {
			messageBox(
				dialogWindow,
				currentMessages().invalidID,
				currentMessages().inputCheckTitle,
				MB_OK|MB_ICONERROR|MB_TOPMOST|MB_SETFOREGROUND,
			)
			procSetFocus.Call(dialogEdit)
			return
		}
		dialogValue = value

	case modePassword:
		if raw == "" {
			messageBox(dialogWindow, currentMessages().emptyPassword, currentMessages().inputCheckTitle, MB_OK|MB_ICONERROR|MB_TOPMOST|MB_SETFOREGROUND)
			procSetFocus.Call(dialogEdit)
			return
		}
		dialogValue = raw
	case modeAISettings:
		if raw == "" {
			messageBox(dialogWindow, currentMessages().errAIKeyEmpty, currentMessages().inputCheckTitle, MB_OK|MB_ICONERROR|MB_TOPMOST|MB_SETFOREGROUND)
			procSetFocus.Call(dialogEdit)
			return
		}
		model := strings.TrimSpace(getWindowText(dialogModelEdit))
		if picker != nil {
			model = picker.selectedModel()
			if model == "" || picker.key != strings.TrimSpace(raw) {
				messageBox(dialogWindow, aiLabel("현재 키로 불러온 목록에서 모델을 선택하세요.", "Select a model from the list loaded for this key."), currentMessages().inputCheckTitle, MB_OK|MB_ICONERROR|MB_TOPMOST|MB_SETFOREGROUND)
				procSetFocus.Call(dialogModelEdit)
				return
			}
		}
		if model == "" {
			messageBox(dialogWindow, currentMessages().errAIModelEmpty, currentMessages().inputCheckTitle, MB_OK|MB_ICONERROR|MB_TOPMOST|MB_SETFOREGROUND)
			procSetFocus.Call(dialogModelEdit)
			return
		}
		dialogValue = raw
		dialogModelValue = model
	}

	dialogCancel = false
	procDestroyWindow.Call(dialogWindow)
	dialogWindow = 0
}

func openProviderKeysPage() {
	verb, _ := syscall.UTF16PtrFromString("open")
	page := "https://openrouter.ai/settings/keys"
	if dialogProvider == openAI {
		page = "https://platform.openai.com/api-keys"
	}
	url, _ := syscall.UTF16PtrFromString(page)
	procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(url)), 0, 0, SW_SHOWNORMAL)
}

func getWindowText(hwnd uintptr) string {
	n, _, _ := procGetWindowTextLenW.Call(hwnd)
	if n == 0 {
		return ""
	}

	buf := make([]uint16, n+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func showError(text string) {
	messageBox(0, text, "Quick Anydesk Connect", MB_OK|MB_ICONERROR|MB_TOPMOST|MB_SETFOREGROUND)
}

func messageBox(hwnd uintptr, text, title string, flags uintptr) {
	messageBoxResult(hwnd, text, title, flags)
}

func messageBoxResult(hwnd uintptr, text, title string, flags uintptr) uintptr {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString(title)

	r, _, _ := procMessageBoxW.Call(
		hwnd,
		uintptr(unsafe.Pointer(t)),
		uintptr(unsafe.Pointer(c)),
		flags,
	)
	return r
}
