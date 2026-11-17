package service

import (
	"encoding/json"
	"testing"
)

func TestBuildKeyboard(t *testing.T) {
	var kb struct {
		InlineKeyboard [][]keyboardButton `json:"inline_keyboard"`
	}
	if err := json.Unmarshal([]byte(buildKeyboard()), &kb); err != nil {
		t.Fatalf("keyboard json: %v", err)
	}
	if len(kb.InlineKeyboard) != 1 || len(kb.InlineKeyboard[0]) != 1 {
		t.Fatalf("keyboard=%+v", kb.InlineKeyboard)
	}
	btn := kb.InlineKeyboard[0][0]
	if btn.Text != sponsorText || btn.URL != sponsorURL || btn.Style != "success" || btn.CallbackData != "" {
		t.Fatalf("button=%+v", btn)
	}
}

func TestFormatMessageBoldPlain(t *testing.T) {
	msg := formatMessage(&DrawResult{
		Qihao: 3481673, Numbers: [3]int{1, 3, 5}, Sum: 9,
		SizeType: "小", ParityType: "单", Pattern: "杂六",
	})
	want := "<b>📢3481673期 1+3+5=9 小单 杂六</b>"
	if msg != want {
		t.Fatalf("got=%q want=%q", msg, want)
	}
}
