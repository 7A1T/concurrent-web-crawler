package utils

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// waitForQuit waits for user to Ctrl+C
// non-blocking
func WaitForQuit(cancelFunc context.CancelFunc) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	
	go func() {
		defer signal.Stop(sigChan)
		count := 0
		for sig := range sigChan {
			count++
			fmt.Println("received signal:", sig)
			if count == 1 {
				cancelFunc()
			} else {
				fmt.Println("forcing exit")
				os.Exit(1)
			}
		}
	}()
}
