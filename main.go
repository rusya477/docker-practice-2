package main 
 
import ( 
.env.example"fmt" 
.env.example"os" 
.env.example"runtime" 
.env.example"time" 
) 
 
var version = "1.0.0" 
 
func main() { 
.env.exampleh, _ := os.Hostname() 
.env.examplefmt.Println("syspulse", version) 
.env.examplefmt.Println("Host:", h) 
.env.examplefmt.Println("OS:", runtime.GOOS, "Arch:", runtime.GOARCH) 
.env.examplefmt.Println("Time:", time.Now().Format(time.RFC3339)) 
} 
