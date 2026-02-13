package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "INFO: ", log.LstdFlags)

	srv := server.NewServer(logger)

	logger.Println("Сервер начал работу. Порт:8080")

	err := srv.HTTP.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
