package service

import (
	"fmt"
	"time"
)

// หลักการ channel:
// ส่ง = ต้องมีคนรับพร้อมกัน
// รับ = ต้องมีคนส่งพร้อมกัน
// ไม่งั้น block (deadlock) ทันที
// เหมือน “ส่งของมือชนมือ”
// แก้ปัญหาโดยการใช้ buffer

func NoBuffer() {
	ch := make(chan int)

	go func() {
		fmt.Println("sending...")
		ch <- 10
		fmt.Println("sent!") // บางทีก็จะไม่ logs เพราะ ch ทำงานเสร็จก่อน
	}()

	x := <-ch

	fmt.Println("recieved!")
	fmt.Println(x)
}

func NoBufferWithDeadLock() {
	ch := make(chan int)

	ch <- 10 // deadlock เพราะกำลังใช้ unbuffered channel แล้ว “ส่งก่อน แต่ยังไม่มีใครรับ”

	time.Sleep(time.Second)
	x := <-ch

	fmt.Println("recieved!")
	fmt.Println(x)
}

func NoBufferWithBuffer() {
	ch := make(chan int, 3)
	// ส่งได้ = capacity - จำนวนที่ยังไม่ถูกอ่าน

	ch <- 10  // [10][_][_]
	ch <- 15  // [10][15][_]
	ch <- 20  // [10][15][20]  ✅ เต็มแล้ว
	x := <-ch // [15][20][_]

	fmt.Println(x) // จะได้ค่า 10

	ch <- 25 // [15][20][25]
	x = <-ch

	fmt.Println(x) // จะได้ค่า 15
}

func NoBufferWithBufferAndDeadlock() {
	ch := make(chan int, 3)

	ch <- 10 // [10][_][_]
	ch <- 15 // [10][15][_]
	ch <- 20 // [10][15][20]
	ch <- 25 // ❌ deadlock เพราะส่งเกิน capacity

	x := <-ch
	fmt.Println(x)
}
