package service

import (
	"context"
	"fmt"
	"time"
)

func DemoWithContext() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	data := make(chan int)
	done := make(chan struct{})

	go producerNumberWithContext(ctx, data)

	go func() {
		consumerNumberWithContext(data, cancel)
		close(done)
	}()

	<-done
}

func producerNumberWithContext(ctx context.Context, d chan int) {
	i := 0

	for {
		i++

		select {
		case d <- i:
			fmt.Println(i, "index on producer")

		case <-ctx.Done():
			fmt.Println("producer stopped:", ctx.Err())

			close(d)
			return
		}
	}
}

func consumerNumberWithContext(d chan int, cancel context.CancelFunc) {
	for i := range d {
		if i <= 10 {
			fmt.Println(i, "index on consumer")
		} else {
			fmt.Println("index more than 10 need to be close")

			cancel()
			return
		}
	}
}
