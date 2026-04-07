package main

import "main/shell"

func main() {
	var admin bool = false

	var s shell.Shell = shell.NewShell(admin)
	s.Start()
}