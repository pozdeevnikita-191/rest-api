package main

import (
	"log"

	"github.com/pozdeevnikita-191/rest-api/cmd/internal/app/apiserver"
)

func main() {
	s := apiserver.New()
	if err := s.Start(); err != nil {
		log.Fatal(err)
	}
}