package main

import (
	"fmt"
	"hxlog/internal/config"
	"hxlog/internal/shell"
	"hxlog/internal/store"
	"os"
)

func main() {
	storeManager := store.Manager{}
	storeManager.Initialize()
	defer storeManager.Db.Close()
	storeManager.Migrate()

	queries := storeManager.NewQueries()
	configManager := config.Manager{}

	appConfiguration, err := configManager.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "hxlog: ", err)
	}

	shellManager := shell.Manager{Queries: queries, Config: appConfiguration, Stdout: os.Stdout, Stderr: os.Stderr}
	err = shellManager.HandleCommand(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "hxlog: ", err)
		os.Exit(1)
	}
}
