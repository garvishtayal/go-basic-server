package main

import (
	"github.com/garvishtayal/go_basic/internal/app"
	"github.com/garvishtayal/go_basic/internal/config"
)

func main() {
	config.LoadEnv()
	app.New().Run()
}
