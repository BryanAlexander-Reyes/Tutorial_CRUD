package models

import ( 
	"time"
)

type Tutoriales struct{
	ID_tutoriales int `json:"id_tutoriales"` // campo id 
	Nombre_tutorial string `json:"nombre_tutorial"`
	Link_tutorial string `json:"link_tutorial"`
	Fecha_publicacion time.Time `json:"fecha_publicacion"`
	Descripcion string `json:"descripcion"`
	Activo bool `json:"activo"`
	Fecha_creacion time.Time `json:"fecha_creacion"`
	Fecha_modificacion time.Time `json:"fecha_modificacion"`
}