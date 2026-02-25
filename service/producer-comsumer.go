package service

import "fmt"

// 🏭 Producer = สร้างข้อมูล / งาน
// 🧑‍🔧 Consumer = รับข้อมูลไปประมวลผล
// 📦 Channel = สายพานลำเลียงของ

func RunProducerAndConsumer() {
	ch := make(chan int)
	done := make(chan struct{})

	go producer(ch)

	go func() {
		consumer(ch)
		close(done)
	}()

	<-done // เมื่อ channel ถูกปิด จะ unblock ทันที
}

func producer(ch chan int) {
	for i := range 5 {
		ch <- i + 1 // ส่งงานเข้า channel
	}

	close(ch) // บอกว่าไม่มีงานแล้ว
}

func consumer(ch chan int) {
	for v := range ch {
		fmt.Println("consume:", v)
	}
}
