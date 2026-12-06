package match

import (
	"sync"
	"time"
)

func RunMatches() {
	var wg sync.WaitGroup

	wg.Add(5)

	for i := 1; i <= 5; i++ {
		go func(id int) {
			defer wg.Done()
			startMatchLoop(id)
		}(i)

		time.Sleep(time.Second / time.Duration(i))
	}

	wg.Wait()
}
