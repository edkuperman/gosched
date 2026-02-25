package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "migrate":
		if len(os.Args) < 3 || os.Args[2] != "up" {
			fmt.Println("Usage: gosched migrate up")
			os.Exit(2)
		}
		if err := migrateCmd(); err != nil {
			log.Fatal(err)
		}
	case "serve":
		if err := serveCmd(); err != nil {
			log.Fatal(err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Println(`gosched

Commands:
  gosched migrate up
  gosched serve

Env:
  GOSCHED_BACKEND=mssql
  MSSQL_CONN=...
  HTTP_ADDR=:18080`)
}
