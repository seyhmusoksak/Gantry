package app

import "time"

// inBatches delivers incoming items in groups at short intervals so that the interface is not flooded with
// one event per item. When the channel closes, it delivers the rest and returns.
func inBatches[T any](in <-chan T, emit func([]T)) {
	ticker := time.NewTicker(logFlushInterval)
	defer ticker.Stop()
	var batch []T
	flush := func() {
		if len(batch) > 0 {
			emit(batch)
			batch = nil
		}
	}
	defer flush()
	for {
		select {
		case item, ok := <-in:
			if !ok {
				return
			}
			batch = append(batch, item)
		case <-ticker.C:
			flush()
		}
	}
}
