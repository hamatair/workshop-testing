package main

import (
	"fmt"
	"log"
	"net/http"

	"ws-testing/integration-test/internal/handler/rest"
	"ws-testing/integration-test/internal/repository"
	"ws-testing/integration-test/internal/service"
	"ws-testing/integration-test/pkg/config"
	"ws-testing/integration-test/pkg/database"
)

func main() {
	config.LoadEnv()

	db := config.ConnectPostgre()

	Repo := repository.NewRepository(db)
	
	Service := service.NewService(Repo)

	Rest := rest.NewRest(Service)

	database.Migration(db)

	Rest.Mount()

	fmt.Println("Server running at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
