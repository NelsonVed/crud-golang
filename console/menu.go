package console

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"

	"crud-golang/models"
	"crud-golang/repository"
)

type Menu struct {
	reader    *bufio.Reader
	profRepo  *repository.ProfesorRepository
	claseRepo *repository.ClaseRepository
	estRepo   *repository.EstudianteRepository
}

func NewMenu(db *sql.DB) *Menu {
	return &Menu{
		reader:    bufio.NewReader(os.Stdin),
		profRepo:  repository.NewProfesorRepository(db),
		claseRepo: repository.NewClaseRepository(db),
		estRepo:   repository.NewEstudianteRepository(db),
	}
}

func (m *Menu) Start() {
	for {
		fmt.Println("=== CRUD Escuela ===")
		fmt.Println("1) Listar profesores")
		fmt.Println("2) Crear profesor")
		fmt.Println("3) Actualizar profesor")
		fmt.Println("4) Eliminar profesor")
		fmt.Println("5) Listar clases")
		fmt.Println("6) Crear clase")
		fmt.Println("7) Actualizar clase")
		fmt.Println("8) Eliminar clase")
		fmt.Println("9) Listar estudiantes")
		fmt.Println("10) Crear estudiante")
		fmt.Println("11) Actualizar estudiante")
		fmt.Println("12) Eliminar estudiante")
		fmt.Println("0) Salir")
		opcion := m.readInt("Elige una opción: ")

		switch opcion {
		case 1:
			m.listProfesores()
		case 2:
			m.createProfesor()
		case 3:
			m.updateProfesor()
		case 4:
			m.deleteProfesor()
		case 5:
			m.listClases()
		case 6:
			m.createClase()
		case 7:
			m.updateClase()
		case 8:
			m.deleteClase()
		case 9:
			m.listEstudiantes()
		case 10:
			m.createEstudiante()
		case 11:
			m.updateEstudiante()
		case 12:
			m.deleteEstudiante()
		case 0:
			fmt.Println("Hasta luego.")
			return
		default:
			fmt.Println("Opción no válida.")
		}
	}
}

func (m *Menu) listProfesores() {
	profesores, err := m.profRepo.GetAll()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if len(profesores) == 0 {
		fmt.Println("No hay profesores registrados.")
		return
	}

	for _, p := range profesores {
		fmt.Printf("[%d] %s %s - %s\n", p.ID, p.Nombre, p.Apellido, p.Email)
	}
}

func (m *Menu) createProfesor() {
	nombre := m.readText("Nombre: ")
	apellido := m.readText("Apellido: ")
	email := m.readText("Email: ")

	id, err := m.profRepo.Create(models.Profesor{
		Nombre:   nombre,
		Apellido: apellido,
		Email:    email,
	})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Profesor creado con ID %d\n", id)
}

func (m *Menu) updateProfesor() {
	id := m.readInt("ID del profesor: ")
	nombre := m.readText("Nuevo nombre: ")
	apellido := m.readText("Nuevo apellido: ")
	email := m.readText("Nuevo email: ")

	err := m.profRepo.Update(models.Profesor{
		ID:       id,
		Nombre:   nombre,
		Apellido: apellido,
		Email:    email,
	})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Profesor actualizado.")
}

func (m *Menu) deleteProfesor() {
	id := m.readInt("ID del profesor: ")
	if err := m.profRepo.Delete(id); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Profesor eliminado.")
}

func (m *Menu) listClases() {
	clases, err := m.claseRepo.GetAll()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if len(clases) == 0 {
		fmt.Println("No hay clases registradas.")
		return
	}

	for _, c := range clases {
		fmt.Printf("[%d] %s (Profesor ID: %d)\n", c.ID, c.Nombre, c.ProfesorID)
	}
}

func (m *Menu) createClase() {
	nombre := m.readText("Nombre de la clase: ")
	descripcion := m.readText("Descripción: ")
	profesorID := m.readInt("ID del profesor asignado: ")

	id, err := m.claseRepo.Create(models.Clase{
		Nombre:      nombre,
		Descripcion: descripcion,
		ProfesorID:  profesorID,
	})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Clase creada con ID %d\n", id)
}

func (m *Menu) updateClase() {
	id := m.readInt("ID de la clase: ")
	nombre := m.readText("Nuevo nombre: ")
	descripcion := m.readText("Nueva descripción: ")
	profesorID := m.readInt("Nuevo ID de profesor: ")

	err := m.claseRepo.Update(models.Clase{
		ID:          id,
		Nombre:      nombre,
		Descripcion: descripcion,
		ProfesorID:  profesorID,
	})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Clase actualizada.")
}

func (m *Menu) deleteClase() {
	id := m.readInt("ID de la clase: ")
	if err := m.claseRepo.Delete(id); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Clase eliminada.")
}

func (m *Menu) listEstudiantes() {
	estudiantes, err := m.estRepo.GetAll()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if len(estudiantes) == 0 {
		fmt.Println("No hay estudiantes registrados.")
		return
	}

	for _, e := range estudiantes {
		fmt.Printf("[%d] %s %s - %s (Clase ID: %d)\n", e.ID, e.Nombre, e.Apellido, e.Email, e.ClaseID)
	}
}

func (m *Menu) createEstudiante() {
	nombre := m.readText("Nombre del estudiante: ")
	apellido := m.readText("Apellido: ")
	email := m.readText("Email: ")
	claseID := m.readInt("ID de la clase: ")

	id, err := m.estRepo.Create(models.Estudiante{
		Nombre:   nombre,
		Apellido: apellido,
		Email:    email,
		ClaseID:  claseID,
	})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Estudiante creado con ID %d\n", id)
}

func (m *Menu) updateEstudiante() {
	id := m.readInt("ID del estudiante: ")
	nombre := m.readText("Nuevo nombre: ")
	apellido := m.readText("Nuevo apellido: ")
	email := m.readText("Nuevo email: ")
	claseID := m.readInt("Nuevo ID de clase: ")

	err := m.estRepo.Update(models.Estudiante{
		ID:       id,
		Nombre:   nombre,
		Apellido: apellido,
		Email:    email,
		ClaseID:  claseID,
	})
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Estudiante actualizado.")
}

func (m *Menu) deleteEstudiante() {
	id := m.readInt("ID del estudiante: ")
	if err := m.estRepo.Delete(id); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Estudiante eliminado.")
}

func (m *Menu) readText(prompt string) string {
	fmt.Print(prompt)
	text, _ := m.reader.ReadString('\n')
	return strings.TrimSpace(text)
}

func (m *Menu) readInt(prompt string) int {
	for {
		value := m.readText(prompt)
		num, err := strconv.Atoi(value)
		if err != nil {
			fmt.Println("Valor inválido, intenta de nuevo.")
			continue
		}
		return num
	}
}
