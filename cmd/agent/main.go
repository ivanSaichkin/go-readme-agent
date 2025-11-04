package main

import "github.com/ivanSaichkin/go-readme-agent/internal/delivery/cli"

func main() {
	handler := cli.NewCLIHandler("", "")
	handler.Handle()
}
