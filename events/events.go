package events

import (
	"errors"
	"fmt"
	"github.com/HoBager/events-calendar/reminder"
	"github.com/araddon/dateparse"
	"github.com/google/uuid"
	"time"
)

func getNextID() string {
	return uuid.New().String() // создает и возвращает уникальный айди
}

type ParsedEvent struct {
	Title    string
	StartAt  time.Time
	Priority Priority
}

type Event struct {
	ID       string             `json:"id"`
	Title    string             `json:"title"`
	StartAt  time.Time          `json:"start_at"`
	Priority Priority           `json:"priority"`
	Reminder *reminder.Reminder `json:"reminder"`
}

var wrongDateFormatError = errors.New("wrong date format")
var wrongTitleFormatError = errors.New("wrong title format")

func (e *Event) UpdateEvent(title string, dateStr string, priority Priority) error {
	newEvent, err := ParseEvent(title, dateStr, priority)
	if err != nil {
		return fmt.Errorf("update reminder error: %w", err)
	}
	e.StartAt = newEvent.StartAt
	e.Title = newEvent.Title
	e.Priority = newEvent.Priority
	return nil
}

func (e *Event) AddReminder(message string, before time.Duration, n func(string)) error {
	at := e.StartAt.Add(-before)
	r, err := reminder.NewReminder(message, at, n)
	if err != nil {
		return fmt.Errorf("create reminder error: %w", err)
	}
	e.Reminder = r
	e.Reminder.Start()
	return nil
}

func (e *Event) RemoveReminder() {
	e.Reminder.Stop()
	e.Reminder = nil
}

func ParseEvent(title string, dateStr string, priority Priority) (ParsedEvent, error) {
	t, err := dateparse.ParseLocal(dateStr)
	if err != nil {
		return ParsedEvent{}, fmt.Errorf("parse event error: %w", wrongDateFormatError)
	}
	isValid := isValidTitle(title)

	if !isValid {
		return ParsedEvent{}, fmt.Errorf("parse event error: %w", wrongTitleFormatError)
	}
	err = priority.Validate()
	if err != nil {
		return ParsedEvent{}, fmt.Errorf("parse event error: %w", err)
	}
	return ParsedEvent{
		Title:    title,
		StartAt:  t,
		Priority: priority,
	}, nil
}

func NewEvent(title string, dateStr string, priority Priority) (*Event, error) {
	e, err := ParseEvent(title, dateStr, priority)
	if err != nil {
		return &Event{}, fmt.Errorf("create new event error: %w", err)
	}
	return &Event{
		ID:       getNextID(),
		Title:    e.Title,
		StartAt:  e.StartAt,
		Priority: e.Priority,
		Reminder: nil,
	}, nil
}
