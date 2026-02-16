package routes

import (
	"log"
	"net/http"

	"github.com/murilosolino/api-rest-go/backend/app/controllers"
	"github.com/murilosolino/api-rest-go/backend/app/middleware"
)

func HandleRequest() {
	r := http.NewServeMux()
	r.HandleFunc("/", controllers.Home)
	r.HandleFunc("GET /api/personalidades", controllers.TodasPersonalidades)
	r.HandleFunc("GET /api/personalidades/{id}", controllers.BuscarPersonalidadePorId)
	r.HandleFunc("POST /api/personalidades", controllers.CriaUmaNovaPersonalidade)
	r.HandleFunc("DELETE /api/personalidades/{id}", controllers.DeletePersonalidade)
	r.HandleFunc("PUT /api/personalidades/{id}", controllers.EditaPersonalidade)

	var handler http.Handler = r
	handler = middleware.ContentTypeMiddleware(handler)
	handler = middleware.CORSMiddleware(handler)

	log.Fatal(http.ListenAndServe(":8000", handler))
}
