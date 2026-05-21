package main

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

const targetURL = "http://localhost:8080/api/resource"

func main() {
	fmt.Println("========================================")
	fmt.Println("Flashcrowd API Protector - Load Test")
	fmt.Println("========================================")
	
	// Phase 1: Normal Traffic (3 seconds, 40 req/sec total)
	// 4 clients doing 10 req/s each
	runPhase("PHASE 1: NORMAL TRAFFIC", 3*time.Second, 4, 10)

	// Phase 2: Spike Traffic (4 seconds, 200 req/sec total)
	// 20 clients doing 10 req/s each. This will trigger the global adaptive throttle.
	runPhase("PHASE 2: TRAFFIC SPIKE", 4*time.Second, 20, 10)

	// Phase 3: Recovery Traffic (4 seconds, 40 req/sec total)
	// 4 clients doing 10 req/s each. This will allow the system to recover.
	runPhase("PHASE 3: RECOVERY", 4*time.Second, 4, 10)
	
	fmt.Println("========================================")
	fmt.Println("Load Test Completed")
}

func runPhase(name string, duration time.Duration, clients int, ratePerClient int) {
	fmt.Printf("\n--- %s ---\n", name)
	fmt.Printf("Duration: %v | Clients: %d | Rate/Client: %d req/sec\n", duration, clients, ratePerClient)
	
	var wg sync.WaitGroup
	var successCount atomic.Uint64
	var rejectedCount atomic.Uint64

	stop := make(chan struct{})

	for i := 1; i <= clients; i++ {
		wg.Add(1)
		go func(clientID int) {
			defer wg.Done()
			ticker := time.NewTicker(time.Second / time.Duration(ratePerClient))
			defer ticker.Stop()

			client := &http.Client{
				Timeout: 2 * time.Second,
				Transport: &http.Transport{
					MaxIdleConnsPerHost: 100,
				},
			}

			req, _ := http.NewRequest("GET", targetURL, nil)
			// Simulate different IPs for different clients
			req.Header.Set("X-Forwarded-For", fmt.Sprintf("192.168.1.%d", clientID))

			for {
				select {
				case <-stop:
					return
				case <-ticker.C:
					resp, err := client.Do(req)
					if err != nil {
						continue
					}
					
					io.Copy(io.Discard, resp.Body)
					resp.Body.Close()

					if resp.StatusCode == http.StatusOK {
						successCount.Add(1)
					} else if resp.StatusCode == http.StatusTooManyRequests {
						rejectedCount.Add(1)
					}
				}
			}
		}(i)
	}

	time.Sleep(duration)
	close(stop)
	wg.Wait()

	total := successCount.Load() + rejectedCount.Load()
	successRate := 0.0
	if total > 0 {
		successRate = float64(successCount.Load()) / float64(total) * 100
	}

	fmt.Printf("Results: %d Total | %d Allowed | %d Blocked (429)\n", total, successCount.Load(), rejectedCount.Load())
	fmt.Printf("Success Rate: %.2f%%\n", successRate)
}
