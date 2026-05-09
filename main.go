package main

import (
	"github.com/TokiTori/anyway/cmd"
)

var Version = "dev"

func main() {
	cmd.Execute(Version)
}
