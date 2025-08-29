package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

func startServer(ctx context.Context, port string, wg *sync.WaitGroup) {
	defer wg.Done()
	
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Printf(" Failed to bind to port %s: %v", port, err)
		return
	}
	fmt.Printf(" myprocess server listening on port %s\n", port)
	defer ln.Close()

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return 
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 1024)
				n, _ := c.Read(buf)
				response := fmt.Sprintf("Response from server on port %s: received '%s'", port, string(buf[:n]))
				c.Write([]byte(response))
				fmt.Printf("🔗 Server %s handled connection: %s\n", port, string(buf[:n]))
			}(conn)
		}
	}()

	<-ctx.Done()
	fmt.Printf(" Shutting down server on port %s\n", port)
}

func tryConnect(ctx context.Context, port string, wg *sync.WaitGroup, successCount *int32) {
	defer wg.Done()

	for i := 1; i <= 5; i++ {
		select {
		case <-ctx.Done():
			fmt.Printf(" Connection attempts to port %s stopped early\n", port)
			return
		default:
			fmt.Printf(" Attempt #%d: Connecting to localhost:%s...\n", i, port)
			
			conn, err := net.DialTimeout("tcp", "localhost:"+port, 2*time.Second)
			if err != nil {
				log.Printf(" Connect #%d to port %s failed: %v", i, port, err)
			} else {
				message := fmt.Sprintf("Hello from client #%d", i)
				conn.Write([]byte(message))
				
				buf := make([]byte, 1024)
				n, _ := conn.Read(buf)
				
				conn.Close()
				atomic.AddInt32(successCount, 1)
				log.Printf(" Connect #%d to port %s succeeded! Response: %s", i, port, string(buf[:n]))
			}
			
			time.Sleep(2 * time.Second)
		}
	}
	fmt.Printf(" Connection attempts to port %s completed\n", port)
}

func main() {
	fmt.Println(" Starting myprocess with TCP server and client testing...")
	
	ctx, cancel := context.WithCancel(context.Background())
	
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	go func() {
		<-sigChan
		fmt.Println("\n  Received interrupt signal, shutting down...")
		cancel()
	}()

	var wg sync.WaitGroup

	fmt.Println(" Starting TCP servers...")
	wg.Add(2)
	go startServer(ctx, "4040", &wg)
	go startServer(ctx, "8080", &wg)

	time.Sleep(3 * time.Second)

	fmt.Println(" Starting connection test threads...")
	var success4040 int32
	var success8080 int32

	wg.Add(2)
	go tryConnect(ctx, "4040", &wg, &success4040)
	go tryConnect(ctx, "8080", &wg, &success8080)

	wg.Wait()

	fmt.Println("\n FINAL RESULTS:")
	fmt.Printf(" Successful connections to port 4040: %d/5\n", success4040)
	fmt.Printf(" Successful connections to port 8080: %d/5\n", success8080)
	
	if success4040 > 0 && success8080 == 0 {
		fmt.Println("\n eBPF selective filtering is working perfectly!")
		fmt.Println("  Port 4040: ALLOWED (connections succeeded)")
		fmt.Println("  Port 8080: BLOCKED (connections failed)")
	} else if success4040 > success8080 {
		fmt.Println("\n eBPF filtering is partially working")
		fmt.Printf("   - Port 4040 had more success (%d vs %d)\n", success4040, success8080)
	} else {
		fmt.Println("\n  eBPF filtering may not be working as expected")
		fmt.Println("   - Both ports had similar results")
	}

	fmt.Println(" Program completed successfully")
}
