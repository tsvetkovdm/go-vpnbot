package broadcast_transport_worker

import (
	"context"
	"errors"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type senderMock struct {
	errs  []error // ошибка на каждый вызов, по порядку
	calls int
	last  tgbotapi.Chattable
}

func (m *senderMock) Send(c tgbotapi.Chattable) (tgbotapi.Message, error) {
	m.calls++
	m.last = c
	if m.calls > len(m.errs) {
		return tgbotapi.Message{}, errors.New("unexpected call")
	}
	return tgbotapi.Message{}, m.errs[m.calls-1]
}

func TestDeliver(t *testing.T) {
	tooMany := &tgbotapi.Error{Code: 429} // RetryAfter = 0 → тест не ждёт
	tooManyAgain := &tgbotapi.Error{Code: 429}
	blocked := &tgbotapi.Error{Code: 403}
	network := errors.New("network")

	tests := []struct {
		name      string
		errs      []error
		wantErr   error
		wantCalls int
	}{
		{name: "success", errs: []error{nil}, wantErr: nil, wantCalls: 1},
		{name: "blocked by user, no retry", errs: []error{blocked}, wantErr: blocked, wantCalls: 1},
		{name: "not a telegram error, no retry", errs: []error{network}, wantErr: network, wantCalls: 1},
		{name: "429 then success", errs: []error{tooMany, nil}, wantErr: nil, wantCalls: 2},
		{name: "429 twice, only one retry", errs: []error{tooMany, tooManyAgain}, wantErr: tooManyAgain, wantCalls: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sender := &senderMock{errs: tt.errs}

			err := deliver(context.Background(), sender, 1, "text")

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v, want %v", err, tt.wantErr)
			}
			if sender.calls != tt.wantCalls {
				t.Errorf("calls = %d, want %d", sender.calls, tt.wantCalls)
			}
		})
	}
}

func TestDeliver_CanceledWhileWaiting(t *testing.T) {
	tooMany := &tgbotapi.Error{Code: 429}
	tooMany.RetryAfter = 30 // без отмены тест висел бы 30 секунд

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	sender := &senderMock{errs: []error{tooMany}}

	err := deliver(ctx, sender, 1, "text")

	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want %v", err, context.Canceled)
	}
	if sender.calls != 1 {
		t.Errorf("calls = %d, want 1", sender.calls)
	}
}

func TestDeliver_RemovesKeyboard(t *testing.T) {
	sender := &senderMock{errs: []error{nil}}

	if err := deliver(context.Background(), sender, 42, "hello"); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}

	msg, ok := sender.last.(tgbotapi.MessageConfig)
	if !ok {
		t.Fatalf("sent %T, want tgbotapi.MessageConfig", sender.last)
	}
	if msg.ChatID != 42 || msg.Text != "hello" {
		t.Errorf("chat/text = %d/%q, want 42/%q", msg.ChatID, msg.Text, "hello")
	}

	markup, ok := msg.ReplyMarkup.(tgbotapi.ReplyKeyboardRemove)
	if !ok || !markup.RemoveKeyboard {
		t.Errorf("reply markup = %#v, want ReplyKeyboardRemove", msg.ReplyMarkup)
	}
}
