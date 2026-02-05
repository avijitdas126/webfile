package main

import (
	_"github.com/avijitdas126/webfile/cmd"
	serve "github.com/avijitdas126/webfile/http"
	"github.com/avijitdas126/webfile/logs"
)

func main() {
	logs.Init()
	//cmd.Execute()
	serve.Execute()
}
