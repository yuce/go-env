package main

import (
	"fmt"

	env "codeberg.org/yuce/go-tickle-env"
)

type Config struct {
	Host   string `ms:"HOST"`
	Port   int    `ms:"PORT"`
	Enable bool   `ms:"ENABLED"`
}

func main() {
	var cfg Config
	if err := env.Load(&cfg); err != nil {
		panic(err)
	}
	fmt.Printf("cfg: %#v\n", cfg)
}
