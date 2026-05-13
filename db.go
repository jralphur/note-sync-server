package main

import (
	"encoding/json"
	"fmt"
	"os"
)

var db map[string]NoteMeta

func init() {
	db = make(map[string]NoteMeta)
	b, err := os.Open("db.json")

	if err != nil {
		fmt.Println("Failed to open db!!")
	}
	defer b.Close()

	dec := json.NewDecoder(b)

	var c Db

	if dec.Decode(&c); err != nil {
		fmt.Println("Failed to decode the db.json file")
	}

	for k, v := range c {
		db[k] = v
	}
	fmt.Println("Initialized db")
}

func syncdb() {
	b, err := os.OpenFile("db.json", os.O_WRONLY|os.O_TRUNC, 0644)

	if err != nil {
		fmt.Println("Failed to open db!!")
	}
	defer b.Close()

	dec := json.NewEncoder(b)

	if dec.Encode(db); err != nil {
		fmt.Println("Failed to decode the db.json file")
	}
}
