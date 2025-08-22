package calendar

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/HoBager/events-calendar/events"
	"github.com/HoBager/events-calendar/storage"
	"os"
	"strconv"
	"strings"
	"time"
)

type Calendar struct {
	CalendarEvents map[string]*events.Event
	storage        storage.Store
	Notification   chan string
}

var notFoundEventError = errors.New("event not found")

func NewCalendar(s storage.Store) *Calendar {
	return &Calendar{CalendarEvents: make(map[string]*events.Event), storage: s, Notification: make(chan string)}
}

func (c *Calendar) Notify(msg string) {
	c.Notification <- msg
}

func (c *Calendar) SetEventReminder(key string, message string, before time.Duration) error {
	e, ok := c.CalendarEvents[key]
	if !ok {
		return notFoundEventError
	}

	err := e.AddReminder(message, before, c.Notify)
	if err != nil {
		return fmt.Errorf("set new reminder error: %w", err)
	}

	return nil
}

func (c *Calendar) Load() error {
	data, err := c.storage.Load()

	if err != nil {
		return fmt.Errorf("calendar load error: %w", err)
	}

	parsedData := make(map[string]events.Event)
	err = json.Unmarshal(data, &parsedData)

	if err != nil {
		return fmt.Errorf("calendar load error: %w", err)
	}
	for k, v := range parsedData {
		c.CalendarEvents[k] = &v
	}
	return nil
}

func (c *Calendar) CancelEventReminder(key string) error {
	e, ok := c.CalendarEvents[key]
	if !ok {
		return notFoundEventError
	}

	e.RemoveReminder()

	return nil
}

func (c *Calendar) Save() error {
	data, err := json.Marshal(c.CalendarEvents)
	if err != nil {
		return fmt.Errorf("calendar save error: %w", err)
	}

	err = c.storage.Save(data)
	if err != nil {
		return fmt.Errorf("calendar save error: %w", err)
	}
	return nil
}

func (c *Calendar) AddEvent(title string, dateStr string, priority events.Priority) (*events.Event, error) {
	e, err := events.NewEvent(title, dateStr, priority)
	if err != nil {
		return &events.Event{}, fmt.Errorf("calendar add event error: %w", err)
	}

	c.CalendarEvents[e.ID] = e

	return e, nil
}

func (c *Calendar) ShowEvents() {
	fmt.Println("--------------------------------------------------------------------------------")
	if len(c.CalendarEvents) == 0 {
		fmt.Println("Список пуст")
	} else {
		for _, e := range c.CalendarEvents {
			fmt.Println(e.Title+" - "+e.StartAt.Format("02.01.2006  15:04:05"), e.Priority, e.Reminder)
		}
	}
	fmt.Println("--------------------------------------------------------------------------------")
}

var searchTitleIsEmptyError = errors.New("search string is empty")

func (c *Calendar) Search(title string) (map[string]*events.Event, error) {
	if len(strings.TrimSpace(title)) == 0 {
		return nil, searchTitleIsEmptyError
	}
	result := map[string]*events.Event{}
	for _, e := range c.CalendarEvents {
		if strings.ToLower(e.Title) == strings.ToLower(title) {
			result[e.ID] = e
		}
	}
	return result, nil
}

var chooseEventListEmptyError = errors.New("choose event list is empty")
var chooseEventKeyNotFoundError = errors.New("choose event key not found")

func (c *Calendar) ChooseEvent(e map[string]*events.Event, msg string) (*events.Event, error) {
	chooseMap := make(map[string]*events.Event)
	var index int64 = 1
	fmt.Println("--------------------------------------------------------------------------------")
	if len(e) == 0 {
		return &events.Event{}, chooseEventListEmptyError
	} else {
		for _, e := range e {
			key := strconv.FormatInt(index, 10)
			chooseMap[key] = e
			index++
		}
	}

	if len(chooseMap) == 1 {
		e, ok := chooseMap["1"]
		if !ok {
			return &events.Event{}, chooseEventKeyNotFoundError
		}
		return e, nil
	} else {
		fmt.Println(msg)
		for key, e := range chooseMap {
			fmt.Println(key+".", e.Title+" - "+e.StartAt.Format("02.01.2006  15:04:05"))
		}
		scanner := bufio.NewScanner(os.Stdin)

		scanner.Scan()
		line := scanner.Text()
		event, ok := chooseMap[line]
		if !ok {
			return &events.Event{}, chooseEventKeyNotFoundError
		}
		fmt.Println()
		fmt.Println("--------------------------------------------------------------------------------")
		return event, nil
	}
}

func (c *Calendar) EditEvent(key string, title string, dateStr string, priority events.Priority) error {

	e, ok := c.CalendarEvents[key]
	if !ok {
		return fmt.Errorf("calendar edit event error: %w", notFoundEventError)
	}
	err := e.UpdateEvent(title, dateStr, priority)
	if err != nil {
		return fmt.Errorf("calendar edit event error: %w", err)
	}

	return nil
}

func (c *Calendar) DeleteEvent(key string) error {
	e, ok := c.CalendarEvents[key]
	if !ok {
		return fmt.Errorf("calendar delete event error: %w", notFoundEventError)
	}
	delete(c.CalendarEvents, key)

	c.Notify(fmt.Sprintln("Событие " + e.Title + "-" + e.StartAt.Format("02.01.2006  15:04:05") + " удалено"))
	return nil
}
