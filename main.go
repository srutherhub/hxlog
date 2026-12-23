package main

import (
	"fmt"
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

	shellManager := shell.Manager{Queries: queries, Stdout: os.Stdout, Stderr: os.Stderr}
	err := shellManager.HandleCommand(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "hxlog: ", err)
		os.Exit(1)
	}
}
