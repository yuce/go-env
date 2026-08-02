package main

import (
	"fmt"
	"os"
	"os/exec"

	"codeberg.org/yuce/go-env"
	"codeberg.org/yuce/go-env/internal"
)

func makeEnv(m map[string]any) []string {
	res := os.Environ()
	for k, v := range m {
		res = append(res, fmt.Sprintf("%s=%v", k, v))
	}
	return res
}

func run() error {
	if len(os.Args) < 2 || (len(os.Args) >= 2 && os.Args[1] == "-h") {
		fmt.Printf("Usage: %s program [arg1 ...]\n", os.Args[0])
		return nil
	}
	m, err := internal.LoadFromPath(env.DefaultFilePath)
	if err != nil {
		return err
	}
	cmd := exec.Command(os.Args[1], os.Args[2:]...)
	cmd.Env = makeEnv(m)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "ERR: %v\n", err)
		os.Exit(1)
	}
}
