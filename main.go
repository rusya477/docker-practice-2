package main

import (
	"fmt"
	"os"
	"runtime"
	"time"
)

var version = "1.0.0"

func main() {
	h, _ := os.Hostname()
	fmt.Println("syspulse", version)
	fmt.Println("Host:", h)
	fmt.Println("OS:", runtime.GOOS, "Arch:", runtime.GOARCH)
	fmt.Println("Time:", time.Now().Format(time.RFC3339))
}
