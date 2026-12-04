package main

import (
	"context"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	idTrayOpenAI   = 2030
	idModelSearch  = 1030
	idReloadModels = 1031
	modelTimer     = 1
	wmTimer        = 0x0113
	editChanged    = 0x0300
	cbGetCurSel    = 0x0147
	cbAddString    = 0x0143
	cbResetContent = 0x014B
	cbSetCurSel    = 0x014E
)

var (
	setTimer       = user32.NewProc("SetTimer")
	killTimer      = user32.NewProc("KillTimer")
	dialogProvider string
	picker         *modelPicker
)

type modelResult struct {
	ids []string
	err error
}
type modelPicker struct {
	search, status  uintptr
	preferred, key  string
	models, visible []string
	cancel          context.CancelFunc
	pending         <-chan modelResult
}

func aiLabel(ko, en string) string {
	if language == "en" {
		return en
	}
	return ko
}
func controlText(hwnd uintptr, msg uintptr, value string) {
	p, _ := syscall.UTF16PtrFromString(value)
	procSendMessageW.Call(hwnd, msg, 0, uintptr(unsafe.Pointer(p)))
}
func (p *modelPicker) stop() {
	killTimer.Call(dialogWindow, modelTimer)
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	p.pending = nil
}
func (p *modelPicker) schedule() {
	p.stop()
	p.key = strings.TrimSpace(getWindowText(dialogEdit))
	p.models = nil
	p.filter()
	if p.key == "" {
		controlText(p.status, wmSetText, aiLabel("API 키를 입력하세요.", "Enter an API key."))
		return
	}
	controlText(p.status, wmSetText, aiLabel("모델 목록을 불러오는 중…", "Loading models…"))
	setTimer.Call(dialogWindow, modelTimer, 650, 0)
}
func (p *modelPicker) tick() {
	if p.pending == nil {
		if p.key == "" {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		p.cancel = cancel
		out := make(chan modelResult, 1)
		p.pending = out
		go func(key string) {
			ids, err := fetchOpenAIModels(ctx, key)
			out <- modelResult{ids, err}
		}(p.key)
		setTimer.Call(dialogWindow, modelTimer, 100, 0)
		return
	}
	select {
	case r := <-p.pending:
		p.stop()
		if r.err != nil {
			controlText(p.status, wmSetText, aiLabel("목록 조회 실패 · ", "Model lookup failed · ")+r.err.Error())
			return
		}
		p.models = r.ids
		p.filter()
	default:
	}
}
func (p *modelPicker) filter() {
	selected := p.selectedModel()
	if selected == "" {
		selected = p.preferred
	}
	procSendMessageW.Call(dialogModelEdit, cbResetContent, 0, 0)
	p.visible = nil
	query := strings.ToLower(strings.TrimSpace(getWindowText(p.search)))
	count := 0
	match := -1
	for _, id := range p.models {
		if strings.Contains(strings.ToLower(id), query) {
			controlText(dialogModelEdit, cbAddString, id)
			p.visible = append(p.visible, id)
			if id == selected {
				match = count
			}
			count++
		}
	}
	if count == 1 {
		match = 0
	}
	if match >= 0 {
		procSendMessageW.Call(dialogModelEdit, cbSetCurSel, uintptr(match), 0)
	}
	if p.models != nil {
		hint := aiLabel("이미지 입력을 지원하는 채팅 모델을 선택하세요.", "Select a chat model that supports image input.")
		if len(p.models) == 0 {
			hint = aiLabel("이 키로 사용할 수 있는 호환 이미지 분석 모델이 없습니다.", "No verified image-analysis models are available for this key.")
		} else if count == 0 {
			hint = aiLabel("일치하는 모델이 없습니다.", "No matching models.")
		}
		controlText(p.status, wmSetText, hint)
	}
}

func (p *modelPicker) selectedModel() string {
	i, _, _ := procSendMessageW.Call(dialogModelEdit, cbGetCurSel, 0, 0)
	if i >= uintptr(len(p.visible)) {
		return ""
	}
	return p.visible[i]
}
