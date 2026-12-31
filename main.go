package main

import (
	"fmt"
	"hxlog/internal/config"
	logging "hxlog/internal/logger"
	"hxlog/internal/shell"
	"hxlog/internal/store"
	"log/slog"
	"os"
)

func main() {
	logFile, err := logging.Setup()
	if err != nil {
		fmt.Fprintln(os.Stderr, "logging setup:", err)
		os.Exit(1)
	}
	defer logFile.Close()

	storeManager := store.Manager{}
	storeManager.Initialize()
	defer storeManager.Db.Close()
	storeManager.Migrate()

	queries := storeManager.NewQueries()

	err = config.InstallConfig()
	if err != nil {
		slog.Error("main: %v", "msg", err.Error())
	}

	appConfiguration, err := config.Load()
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
