package main

import (
	"fmt"
	"log"
	"net/http"
	// "github.com/Ashu4087/task-orchestrator/cmd/internal/database"
	// "env"
)

func main() {

	http.HandleFunc("/submit-job", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Job submitted successfully")
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
