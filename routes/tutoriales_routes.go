package routes

import (
	"Tutorial_CRUD/controllers"
	"github.com/gorilla/mux"
)

//Registro de ruutas para la tabla usuario

func RegisterTutorialesRoutes(r *mux.Router){
	r.HandleFunc("/tutorial", controllers.GetALLTutorial).Methods("GET")
	r.HandleFunc("/tutorial/{id}", controllers.GetTutorialesByID).Methods("GET")
	r.HandleFunc("/tutorial", controllers.CreateTutorial).Methods("POST")
	r.HandleFunc("/tutorial/{id}", controllers.UpdateTutoriales).Methods("PUT")
	r.HandleFunc("/tutorial/{id}", controllers.DeletTutoriales).Methods("DELETE")
}