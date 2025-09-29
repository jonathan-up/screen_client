package app

var (
	HUB            = NewHub()
	ChainImageData = make(chan []byte)
)
