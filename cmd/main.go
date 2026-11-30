package main

import (
	_ "time/tzdata" // база таймзон в бинарнике: в alpine её нет, а TZ_NAME нужен для «сегодня»

	"github.com/YerzhanAkhmetov/birthday/internal/app"
)

func main() {
	a := &app.App{}

	a.Init()
	a.PreStartHook()
	a.Start()
	a.Listen()
	a.Stop()
	a.WaitJobs()
	a.Exit()
}
