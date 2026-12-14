// Command helper is a process for the tests of the development loop's
// process handling. Its first argument chooses what it does:
//
//	stubborn  ignores interrupts, prints "ready", and runs until killed
//	parent    starts a stubborn child, prints "child <pid>", and runs until
//	          interrupted
//	orphan    starts a stubborn child, prints "child <pid>", and exits
//	listen    ignores interrupts, listens on the TCP address in the second
//	          argument, prints "ready", and runs until killed
//	holder    starts a listen child on that address, prints "child <pid>",
//	          and runs until interrupted
//
// Children inherit the standard output, so they keep its pipe open.
package main

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"time"
)

func main() {
	switch os.Args[1] {
	case "stubborn":
		signal.Ignore(os.Interrupt)
		fmt.Println("ready")
		sleep()
	case "listen":
		signal.Ignore(os.Interrupt)
		ln, err := net.Listen("tcp", os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer ln.Close()
		fmt.Println("ready")
		sleep()
	case "parent", "orphan", "holder":
		child := exec.Command(os.Args[0], "stubborn")
		if os.Args[1] == "holder" {
			child = exec.Command(os.Args[0], "listen", os.Args[2])
		}
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		if err := child.Start(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("child %d\n", child.Process.Pid)
		if os.Args[1] == "orphan" {
			os.Exit(0)
		}
		sleep()
	}
}

// sleep blocks until the process is ended. A bare select {} would not: Go
// stops a program whose goroutines all block forever.
func sleep() {
	for {
		time.Sleep(time.Hour)
	}
}
