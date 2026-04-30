package controllers

import (
	"Tutorial_CRUD/models"
	"Tutorial_CRUD/config"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux" 
)

func respondJSON(w http.ResponseWriter, status int, payload interface{}){
	w.Header().Set("Content-type","application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func GetALLTutorial(w http.ResponseWriter, r *http.Request) {
	query := "SELECT id_tutoriales, nombre_tutorial,link_tutorial, fecha_publicacion, descripcion, activo FROM tutoriales WHERE 1=1"

	rows, err := config.DB.Query(query)
	if err != nil {
		respondJSON(w, 500,map[string]string{"Error":"Error"})
		return
	}

	defer rows.Close()

	var Tutorial []models.Tutoriales

	for rows.Next() {
		var t models.Tutoriales

		rows.Scan(&t.ID_tutoriales, &t.Nombre_tutorial,&t.Link_tutorial, &t.Fecha_publicacion, &t.Descripcion,&t.Activo)
		Tutorial = append(Tutorial, t)

	}

	respondJSON(w, 200, Tutorial)
	
}

func GetTutorialesByID(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	var t models.Tutoriales

	err := config.DB.QueryRow(
		"SELECT id_tutoriales, nombre_tutorial,link_tutorial, fecha_publicacion, descripcion, activo FROM tutoriales WHERE id_tutoriales = $1",
		id,
	).Scan(&t.ID_tutoriales, &t.Nombre_tutorial,&t.Link_tutorial, &t.Fecha_publicacion, &t.Descripcion,&t.Activo)

	if err != nil{
		respondJSON(w, 500,map[string]string{"Error":"Error"})
		return
	}
	respondJSON(w, 200, t)
}


func CreateTutorial(w http.ResponseWriter, r *http.Request) {
	var c models.Tutoriales

	json.NewDecoder(r.Body).Decode(&c)

	err := config.DB.QueryRow(
		"INSERT INTO tutoriales (nombre_tutorial,link_tutorial, fecha_publicacion, descripcion, activo) VALUES ($1, $2, $3, $4, $5) RETURNING id_tutoriales",
		c.Nombre_tutorial, c.Link_tutorial, c.Fecha_publicacion, c.Descripcion, c.Activo,
	).Scan(&c.ID_tutoriales)

	if err != nil {
		respondJSON(w, 500,map[string]string{"Error":"Error"})
		return
	}
	respondJSON(w, 201, map[string]string{"Message": "Dato Creado"})
}


func UpdateTutoriales(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]

	var t models.Tutoriales
	json.NewDecoder(r.Body).Decode(&t)

	_, err := config.DB.Exec(
		"UPDATE tutoriales SET nombre_tutorial = $1, link_tutorial= $2, fecha_publicacion = $3, descripcion = $4 ,activo = $5 WHERE id = $6",
		t.Nombre_tutorial, t.Link_tutorial, t.Fecha_publicacion, t.Descripcion, t.Activo, id,
	)
	if err != nil {
		respondJSON(w, 500,map[string]string{"Error":"Error"})
		return
	}
	respondJSON(w, 200, map[string]string{"Message": "Dato Actualizado"})
}


func DeletTutoriales(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id := params["id"]
	
	_, err := config.DB.Exec("DELETE FROM tutoriales WHERE id = $1", id)

	if err != nil {
		respondJSON(w, 500,map[string]string{"Error":"Error"})
		return
	}
	respondJSON(w, 200, map[string]string{"Message": "Dato eliminado"})
}
