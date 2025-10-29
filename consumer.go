package main

import (
	"sync"
)

func emailWorker(id int, ch chan Recipient, wg *sync.WaitGroup) {

	defer wg.Done()

	for recipient := range ch {
		// fmt.Println(id, recipient)   We dont need to send now its only for temp. We need to send email.
	}
}
