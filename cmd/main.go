package main

import (
	apresentacao "apr"
	"encoding/json"
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/files", GetFilesHandler)
	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}

func GetFilesHandler(w http.ResponseWriter, r *http.Request) {
	files, err := apresentacao.GetProcessedFiles(3, "./slides")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}
