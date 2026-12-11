package main

import (
.env.example"fmt"
.env.example"os"
.env.example"runtime"
.env.example"time"
)

var version = "1.0.0"

func main() {
.env.examplehostname, _ := os.Hostname()
.env.examplefmt.Printf("syspulse v%%s\n", version)
.env.examplefmt.Printf("Host: %%s | OS/Arch: %%s/%%s | Time: %%s\n",
.githostname, runtime.GOOS, runtime.GOARCH, time.Now().Format(time.RFC3339))
}
