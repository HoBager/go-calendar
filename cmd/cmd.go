package cmd

import (
	"fmt"
	"github.com/HoBager/events-calendar/calendar"
	"github.com/HoBager/events-calendar/events"
	"github.com/HoBager/events-calendar/logger"
	"github.com/c-bata/go-prompt"
	"github.com/google/shlex"
	"os"
	"strings"
	"sync"
	"time"
)

type Cmd struct {
	calendar *calendar.Calendar
	logs     *[]Log
}

var mu sync.Mutex
var suggestions = []prompt.Suggest{
	{Text: "add", Description: "Добавить событие"},
	{Text: "list", Description: "Показать все события"},
	{Text: "remove", Description: "Удалить событие"},
	{Text: "update", Description: "Обновить событие"},
	{Text: "reminder", Description: "Добавить напоминание"},
	{Text: "remove-reminder", Description: "Удалить напоминание"},
	{Text: "log", Description: "Показать логи"},
	{Text: "help", Description: "Показать справку"},
	{Text: "exit", Description: "Выйти из программы"},
}

const (
	AddLengthErr            = "Формат: add \"название события\" \"дата и время\" \"приоритет\""
	UpdateLengthErr         = "Формат: update \"старое название события\" \"название события\" \"дата и время\" \"приоритет\""
	RemoveLengthErr         = "Формат: remove \"название события\""
	ReminderLengthErr       = "Формат: setReminder \"название события\" \"сообщение\" \"за сколько напомнить\""
	RemoveReminderLengthErr = "Формат remove-reminder: \"название события\""
)

func (c *Cmd) GetUserInputMessage(input string) string {
	return fmt.Sprintln("Пользователь ввел: ", input)
}

func NewCmd(c *calendar.Calendar) *Cmd {
	return &Cmd{c, &[]Log{}}
}

func (c *Cmd) ShowLogs() {
	for _, log := range *c.logs {
		fmt.Println(log.Date.Format("02.01.2006 15:04"), "-", log.Message)
	}
}

func (c *Cmd) AddLog(message string) {
	mu.Lock()
	*c.logs = append(*c.logs, Log{Date: time.Now(), Message: message})
	mu.Unlock()
}

func help() {
	fmt.Println("-------------------------------------------------")
	for _, s := range suggestions {
		fmt.Printf("%v - %v\n", s.Text, s.Description)
	}
	fmt.Println("-------------------------------------------------")
}

func (c *Cmd) executor(input string) {

	parts, err := shlex.Split(input)
	if err != nil {
		fmt.Println(err)
		c.AddLog(err.Error())
		logger.Error(err.Error())
		return
	}
	cmd := strings.ToLower(parts[0])
	userInputMessage := c.GetUserInputMessage(input)
	c.AddLog(userInputMessage)
	logger.Info(userInputMessage)

	switch cmd {
	case "add":
		if len(parts) < 4 {
			fmt.Println(AddLengthErr)
			c.AddLog(AddLengthErr)
			logger.Error(AddLengthErr)
			return
		}
		title := parts[1]
		date := parts[2]
		priority := events.Priority(parts[3])
		e, err := c.calendar.AddEvent(title, date, priority)
		if err != nil {
			fmt.Println("Ошибка добавления:", err)
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		} else {
			message := fmt.Sprintln("Событие:", e.Title, "добавлено")
			fmt.Println(message)
			c.AddLog(message)
		}

	case "update":
		if len(parts) < 4 {
			fmt.Println(UpdateLengthErr)
			c.AddLog(UpdateLengthErr)
			logger.Error(UpdateLengthErr)
			return
		}
		oldTitle := parts[1]
		title := parts[2]
		date := parts[3]
		priority := events.Priority(parts[4])
		variants, err := c.calendar.Search(oldTitle)
		if err != nil {
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		}

		e, err := c.calendar.ChooseEvent(variants, "Введите номер события которое хотите обновить")
		if err != nil {
			fmt.Println(err)
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		}
		err = c.calendar.EditEvent(e.ID, title, date, priority)
		if err != nil {
			fmt.Println("Ошибка добавления:", err)
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		} else {
			message := fmt.Sprintln("Событие:", e.Title, e.StartAt.Format("02.01.2006 15:04"), e.ID, "изменено")
			fmt.Println(message)
			c.AddLog(message)
			logger.Info(message)
			return
		}
	case "remove":
		if len(parts) < 2 {
			fmt.Println(RemoveLengthErr)
			c.AddLog(RemoveLengthErr)
			logger.Error(RemoveLengthErr)
			return
		}
		title := parts[1]
		variants, err := c.calendar.Search(title)
		if err != nil {
			fmt.Println(err)
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		}

		e, err := c.calendar.ChooseEvent(variants, "Введите номер события которое хотите удалить")
		if err != nil {
			fmt.Println(err)
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		}
		err = c.calendar.DeleteEvent(e.ID)
		if err != nil {
			fmt.Println(err)
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		}
	case "reminder":
		if len(parts) < 3 {
			fmt.Println(ReminderLengthErr)
			c.AddLog(ReminderLengthErr)
			logger.Error(ReminderLengthErr)
			return
		}
		title := parts[1]
		message := parts[2]
		at := parts[3]

		variants, err := c.calendar.Search(title)
		if err != nil {
			fmt.Println(err)
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		}
		fmt.Println()
		e, err := c.calendar.ChooseEvent(variants, "Введите номер события к которому создать напоминание")
		if err != nil {
			fmt.Println(err)
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		}
		parsedAt, err := time.ParseDuration(at)
		if err != nil {
			fmt.Println(err)
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		}
		err = c.calendar.SetEventReminder(e.ID, message, parsedAt)
		if err != nil {
			message := fmt.Sprintln("Ошибка добавления напоминания:", err)
			fmt.Println(message)
			c.AddLog(message)
			logger.Error(err.Error())
			return
		} else {
			message := fmt.Sprintln("К событию:", e.Title, e.StartAt.Format("02.01.2006 15:04"), e.ID, "добавленно напоминание -", e.Reminder.Message)
			fmt.Println(message)
			c.AddLog(message)
			logger.Info(message)
			return
		}
	case "remove-reminder":
		if len(parts) < 2 {
			fmt.Println(RemoveReminderLengthErr)
			c.AddLog(RemoveReminderLengthErr)
			logger.Error(RemoveReminderLengthErr)
			return
		}
		title := parts[1]
		searchResults, err := c.calendar.Search(title)
		if err != nil {
			fmt.Println(err)
			c.AddLog(err.Error())
			logger.Error(err.Error())

		}
		e, err := c.calendar.ChooseEvent(searchResults, "Выберите событие к которому хотите создать напоминание")
		if err != nil {
			fmt.Println(err)
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		}
		err = c.calendar.CancelEventReminder(title)
		if err != nil {
			message := fmt.Sprintln("Ошибка добавления напоминания:", err)
			fmt.Println(message)
			c.AddLog(message)
			logger.Error(err.Error())
			return
		} else {
			message := fmt.Sprintln("К событию:", e.Title, e.StartAt.Format("02.01.2006 15:04"), e.ID, "добавленно напоминание -", e.Reminder.Message)
			fmt.Println(message)
			c.AddLog(message)
			logger.Info(message)
			return
		}
	case "list":
		c.calendar.ShowEvents()
	case "log":
		c.ShowLogs()
	case "help":
		help()
	case "exit":
		close(c.calendar.Notification)
		err := c.calendar.Save()
		if err != nil {
			c.AddLog(err.Error())
			logger.Error(err.Error())
			return
		}
		os.Exit(0)
	default:
		message := fmt.Sprintln("Неизвестная команда:", cmd)
		fmt.Println(message)
		c.AddLog(message)
		logger.Error(message)
		fmt.Println("Введите 'help' для списка команд")
	}

}

func (c *Cmd) completer(d prompt.Document) []prompt.Suggest {
	return prompt.FilterHasPrefix(suggestions, d.GetWordBeforeCursor(), true)
}

func (c *Cmd) Run() {
	p := prompt.New(c.executor, c.completer, prompt.OptionPrefix(">"))
	go func() {
		for msg := range c.calendar.Notification {
			fmt.Println(msg)
			c.AddLog(msg)
			logger.Info(msg)
		}
	}()
	p.Run()
}
