package service

import (
	"basic-channel/models"
	"fmt"
)

func Demo() {
	data := models.Data{
		Index:  make(chan int),
		IsQuit: make(chan chan error),
	}

	done := make(chan struct{})

	go producerNumber(data)

	go func() {
		consumerNumber(data)
		close(done)
	}()

	<-done
}

func producerNumber(d models.Data) {
	i := 0

	for {
		i++
		fmt.Println(i, "index on producer")

		select {
		case d.Index <- i:
		case quit := <-d.IsQuit:
			fmt.Println("close channel")

			close(d.Index)
			close(quit)

			return // ถ้าไม่มี return เมื่อ close ch ไปแล้วแต่ loop ยังวนต่อ ทำให้เกิด panic
		}
	}
}

func consumerNumber(d models.Data) {
	for i := range d.Index {
		if i <= 10 {
			fmt.Println(i, "index on consumer")
		} else {
			fmt.Println("index more than 10 need to be close")
			// must not close in consumer

			d.CloseChannel()
		}
	}
}
