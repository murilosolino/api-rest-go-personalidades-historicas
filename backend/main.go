package main

import (
	"fmt"

	"github.com/murilosolino/api-rest-go/backend/config/database"
	"github.com/murilosolino/api-rest-go/backend/config/routes"
)

func main() {
	database.CreateConnection()
	fmt.Println("Subindo servidor na porta :8000")
	routes.HandleRequest()
}
