package main

import (
	"github.com/HoBager/events-calendar/calendar"
	"github.com/HoBager/events-calendar/cmd"
	"github.com/HoBager/events-calendar/logger"
	"github.com/HoBager/events-calendar/storage"
)

func main() {
	s := storage.NewJsonStorage("storage.json")
	c := calendar.NewCalendar(s)
	err := logger.Init("app.log")
	if err != nil {
		return
	}
	cli := cmd.NewCmd(c)

	err = c.Load()
	if err != nil {
		return
	}
	cli.Run()

	defer c.Save()
}
