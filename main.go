package main

import (
	"bytes"
	"sync"
	"text/template"
)

type Recipient struct {
	Name  string
	Email string
}

func main() {

	recipientChannel := make(chan Recipient)

	// loadRecipient("./emails.csv", recipientChannel)
	// emailWorker(1, recipientChannel)  //If we are writing like this then deadlock was created because there was no consumer ready to take it. So we will use goroutine.

	go func() {
		loadRecipient("./emails.csv", recipientChannel)
	}()

	var wg sync.WaitGroup

	workerCount := 5
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go emailWorker(i, recipientChannel, &wg)
	}

	wg.Wait()

	// time.Sleep(2 * time.Second) //Not a good practice but temp we use it to make the main run, otherwise our main will stop and all the goroutine in channel will not run.
}

func executeTemplate(r Recipient) (string, error) {
	t, err := template.ParseFiles("email.tmpl")

	if err != nil {
		return "", err
	}

	var tpl bytes.Buffer
	err = t.Execute(&tpl, r)
	if err != nil {
		return "", err
	}

	return tpl.String(), nil
}
