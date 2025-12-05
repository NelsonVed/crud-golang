package models

// Profesor representa a un docente dentro de la escuela.
type Profesor struct {
	ID       int
	Nombre   string
	Apellido string
	Email    string
}

// Clase describe un curso dictado por un profesor.
type Clase struct {
	ID          int
	Nombre      string
	Descripcion string
	ProfesorID  int
}

// Estudiante representa una persona inscrita a una clase.
type Estudiante struct {
	ID       int
	Nombre   string
	Apellido string
	Email    string
	ClaseID  int
}
