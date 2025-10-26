package main

import (
	"encoding/csv"
	"fmt"
	"os"
)

func loadRecipient(filePath string, ch chan Recipient) error {

	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	r := csv.NewReader(f)
	records, err := r.ReadAll()
	if err != nil {
		return err
	}

	for _, record := range records[1:] { //Loop is started from index 1 because at index zero variables Name, Index is written and we only want the data.
		fmt.Println(record)

		// Get records and send it to consumers. For this we will need queue structure type amd hence we will utilize channels concept.

		ch <- Recipient{ //send ->  consumer ->  channels
			Name:  record[0],
			Email: record[1],
		}
	}

	return nil
}
