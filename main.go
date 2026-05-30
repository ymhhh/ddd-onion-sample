// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package main

import (
	"log"

	"github.com/ymhhh/ddd-onion-sample/infrastructure"
)

func main() {
	if err := infrastructure.MainEntry(); err != nil {
		log.Fatal(err)
	}

	infrastructure.MockEntryGetUser()
}
