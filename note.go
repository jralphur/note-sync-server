package main

type Note struct {
	Filename         string   `json:"filename"`
	LastModification int64    `json:"lastModification"`
	Content          string   `json:"content"`
	References       []string `json:"references"`
}

type NoteMeta struct {
	LastModification int64    `json:"lastModification"`
	Content          string   `json:"content"`
	Refs             []string `json:"refs"`
}

type Db map[string]NoteMeta

type Notes struct {
	Notes []Note `json:"notes"`
}

type ServerError struct {
	Error string `json:"error"`
}
