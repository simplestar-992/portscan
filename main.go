package main

import (
	"fmt"
	"net"
	"sync"
	"time"
)

var timeout = time.Millisecond * 200

func main() {
	fmt.Println("PortScan - TCP Port Scanner")
	fmt.Println("===========================")
	
	hosts := []string{"localhost", "127.0.0.1"}
	ports := []int{22, 80, 443, 8080, 3306, 5432, 6379, 27017}
	
	var wg sync.WaitGroup
	for _, host := range hosts {
		for _, port := range ports {
			wg.Add(1)
			go func(h string, p int) {
				defer wg.Done()
				checkPort(h, p)
			}(host, port)
		}
	}
	wg.Wait()
}

func checkPort(host string, port int) {
	addr := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return
	}
	conn.Close()
	fmt.Printf("✅ %s\n", addr)
}
