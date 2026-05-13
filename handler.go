package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
)

func syncServer(w http.ResponseWriter, r *http.Request) {
	enc := json.NewEncoder(w)

	switch req := r.Method; req {
	case http.MethodGet:
		params := r.URL.Query()
		if fns, ok := params["filename"]; ok {
			notes := make([]Note, 0, len(params))
			for _, fn := range fns {
				if _, ok := db[fn]; !ok {
					w.WriteHeader(http.StatusBadRequest)
					enc.Encode(&ServerError{"No such file " + fn})
					return
				}
				f, err := os.Open(fn)
				if err != nil {
					w.WriteHeader(http.StatusBadRequest)
					enc.Encode(&ServerError{"Failed to read file " + fn})
					return
				}
				defer f.Close()
				stat, _ := f.Stat()
				sb := new(strings.Builder)
				io.Copy(sb, f)
				n := Note{
					f.Name(),
					stat.ModTime().Unix(),
					sb.String(),
					db[f.Name()].Refs,
				}
				notes = append(notes, n)
				notesresp := Notes{notes}
				w.WriteHeader(http.StatusOK)
				enc.Encode(notesresp)
			}
		} else {
			w.WriteHeader(http.StatusOK)
			enc.Encode(db)
		}
	case http.MethodPost:
		var n Notes
		dec := json.NewDecoder(r.Body)

		if err := dec.Decode(&n); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			enc.Encode(&ServerError{Error: "Failed to decode: " + err.Error()})
			return
		}

		for _, note := range n.Notes {
			name, modtime, refs, content := note.Filename, note.LastModification, note.References, note.Content
			if db[name].LastModification <= modtime {
				f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE, 0644)
				if err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					enc.Encode(&ServerError{"Failed to open file for writing " + err.Error()})
				}
				defer f.Close()

				f.WriteString(note.Content)
				db[name] = NoteMeta{modtime, content, refs}
				syncdb()
			}
		}
	}
}
