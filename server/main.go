package main

import (
	"os"
	"tuneslap/app"
	"tuneslap/migrations"
)

func main() {
	// one-off maintenance commands
	if len(os.Args) > 1 && os.Args[1] == migrations.StorageURLsCommand {
		if err := migrations.RunStorageURLs(os.Args[2:], os.Stdout); err != nil {
			println(err.Error())
			os.Exit(1)
		}
		return
	}

	// setup and run app
	err := app.SetupAndRunApp()
	if err != nil {
		panic(err)
	}
}
