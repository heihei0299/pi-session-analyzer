package main

import (
	"errors"
	"flag"
	"log"
	"os"

	"github.com/egoist/mygo"
)

func main() {
	mygo.App.SetName("Token Analyzer Desktop")
	flags, err := parseAppFlags(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		log.Printf("参数错误: %v", err)
		os.Exit(2)
	}
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	a := newApp(flags)
	mygo.App.OnSecondInstance(func([]string, string) {
		if a.win != nil {
			a.win.Show()
			a.win.Focus()
		}
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.stop() })
	mygo.App.WhenReady(a.start)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
