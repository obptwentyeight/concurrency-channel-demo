package models

type Data struct {
	Index  chan int
	IsQuit chan chan error
}

func (d *Data) CloseChannel() {
	ch := make(chan error)

	d.IsQuit <- ch
}
