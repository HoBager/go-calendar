package reminder

import (
	"errors"
	"strings"
	"time"
)

type Reminder struct {
	Message  string       `json:"message"`
	At       time.Time    `json:"at"`
	Sent     bool         `json:"sent"`
	Timer    *time.Timer  `json:"-"`
	Notifier func(string) `json:"-"`
}

var ErrEmptyMessage = errors.New("message is empty")

func NewReminder(message string, at time.Time, n func(string)) (*Reminder, error) {
	if len(strings.TrimSpace(message)) == 0 {
		return nil, ErrEmptyMessage
	}
	return &Reminder{message, at, false, nil, n}, nil
}

func (r *Reminder) Send() {
	if r.Sent {
		return
	}
	r.Notifier(r.Message)
	r.Sent = true
}

func (r *Reminder) Start() {
	r.Timer = time.AfterFunc(time.Until(r.At), r.Send)
}

func (r *Reminder) Stop() {
	r.Timer.Stop()
}
