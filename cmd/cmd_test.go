package cmd

import (
	"github.com/HoBager/events-calendar/calendar"
	"strings"
	"sync"
	"testing"
)

func TestGetUserInputMessage(t *testing.T) {
	cmd := NewCmd(&calendar.Calendar{})
	input := "add бегит"
	result := cmd.GetUserInputMessage(input)
	if !strings.HasPrefix(result, "Пользователь ввел: ") {
		t.Errorf("Result должен начинаться с - 'Пользователь ввел: ', получено: %q", result)
	}

	if !strings.Contains(result, input) {
		t.Errorf("Result должен содерожать %q, получено: %q", input, result)
	}
}

func TestAddLog(t *testing.T) {
	cmd := NewCmd(&calendar.Calendar{})
	wg := &sync.WaitGroup{}
	cmd.AddLog("test")
	if len(*cmd.logs) == 0 {
		t.Errorf("No logs added")
	}

	cmd = NewCmd(&calendar.Calendar{})

	wg.Add(2)
	go func() {
		defer wg.Done()
		cmd.AddLog("test1")
	}()
	go func() {
		defer wg.Done()
		cmd.AddLog("test2")
	}()
	wg.Wait()
	if len(*cmd.logs) != 2 {
		t.Errorf("Длина должна быть равна - 2")
	}
}
