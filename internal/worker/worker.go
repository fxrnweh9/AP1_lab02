package worker

import (
	"fmt"
	"time"
)

func StartWorker(stopChan <-chan struct{}, getStats func() (requests int64, keys int)) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			requests, keys := getStats()
			fmt.Printf("[Worker] Requests: %d | Keys: %d\n", requests, keys)
		case <-stopChan:
			fmt.Println("[Worker] Stopping...")
			return
		}
	}
}
