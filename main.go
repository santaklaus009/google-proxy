package main

import (
	"io"
	"log"
	"net"
	"os"
	"sync"
	"time"
)

func getenvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func handleClient(clientConn net.Conn, targetAddr string, dialTimeout time.Duration) {
	defer clientConn.Close()

	if tc, ok := clientConn.(*net.TCPConn); ok {
		_ = tc.SetKeepAlive(true)
		_ = tc.SetKeepAlivePeriod(30 * time.Second)
		_ = tc.SetNoDelay(true)
	}

	remoteConn, err := net.DialTimeout("tcp", targetAddr, dialTimeout)
	if err != nil {
		log.Printf("dial %s failed: %v", targetAddr, err)
		return
	}
	defer remoteConn.Close()

	if tc, ok := remoteConn.(*net.TCPConn); ok {
		_ = tc.SetKeepAlive(true)
		_ = tc.SetKeepAlivePeriod(30 * time.Second)
		_ = tc.SetNoDelay(true)
	}

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		_, _ = io.Copy(remoteConn, clientConn)
		if tc, ok := remoteConn.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()

	go func() {
		defer wg.Done()
		_, _ = io.Copy(clientConn, remoteConn)
		if tc, ok := clientConn.(*net.TCPConn); ok {
			_ = tc.CloseWrite()
		}
	}()

	wg.Wait()
}

func main() {
	port := getenvDefault("PORT", "8080")
	targetIP := os.Getenv("V2RAY_SERVER_IP")
	if targetIP == "" {
		log.Fatal("V2RAY_SERVER_IP is required")
	}
	targetPort := getenvDefault("V2RAY_SERVER_PORT", "299")
	targetAddr := net.JoinHostPort(targetIP, targetPort)

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("listen :%s failed: %v", port, err)
	}
	defer listener.Close()

	log.Printf("listening on :%s -> %s", port, targetAddr)

	for {
		clientConn, err := listener.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		go handleClient(clientConn, targetAddr, 5*time.Second)
	}
}
