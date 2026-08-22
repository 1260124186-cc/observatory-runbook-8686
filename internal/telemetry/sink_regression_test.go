package telemetry

import (
	"sync"
	"testing"
)

func TestConcurrentEventSink(t *testing.T) {
	s := New()
	const workers = 24
	const eventsPerWorker = 80
	var wg sync.WaitGroup
	wg.Add(workers)
	for worker := 0; worker < workers; worker++ {
		go func(id int) {
			defer wg.Done()
			for n := 0; n < eventsPerWorker; n++ {
				s.Emit("exposure.captured", map[string]string{"worker": string(rune('a' + id%26))})
			}
		}(worker)
	}
	wg.Wait()
	if got, want := len(s.Snapshot()), workers*eventsPerWorker; got != want {
		t.Fatalf("event count = %d, want %d", got, want)
	}
}
