package main

import (
	"context"
	"log"

	"github.com/Xlussov/ossp-exam-golang/internal/app"
)

func main() {
	if err := app.New().Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
