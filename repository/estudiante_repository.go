package repository

import (
	"context"
	"database/sql"
	"fmt"

	"crud-golang/models"
)

type EstudianteRepository struct {
	db *sql.DB
}

func NewEstudianteRepository(db *sql.DB) *EstudianteRepository {
	return &EstudianteRepository{db: db}
}

func (r *EstudianteRepository) Create(estudiante models.Estudiante) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	query := `INSERT INTO dbo.Estudiantes (nombre, apellido, email, id_clase) OUTPUT INSERTED.id_estudiante VALUES (@p1, @p2, @p3, @p4)`
	var id int
	if err := r.db.QueryRowContext(ctx, query, estudiante.Nombre, estudiante.Apellido, estudiante.Email, estudiante.ClaseID).Scan(&id); err != nil {
		return 0, fmt.Errorf("crear estudiante: %w", err)
	}

	return id, nil
}

func (r *EstudianteRepository) GetAll() ([]models.Estudiante, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	rows, err := r.db.QueryContext(ctx, `SELECT id_estudiante, nombre, apellido, email, id_clase FROM dbo.Estudiantes ORDER BY id_estudiante`)
	if err != nil {
		return nil, fmt.Errorf("listar estudiantes: %w", err)
	}
	defer rows.Close()

	var estudiantes []models.Estudiante
	for rows.Next() {
		var e models.Estudiante
		if err := rows.Scan(&e.ID, &e.Nombre, &e.Apellido, &e.Email, &e.ClaseID); err != nil {
			return nil, err
		}
		estudiantes = append(estudiantes, e)
	}

	return estudiantes, rows.Err()
}

func (r *EstudianteRepository) Update(estudiante models.Estudiante) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	query := `UPDATE dbo.Estudiantes SET nombre = @p1, apellido = @p2, email = @p3, id_clase = @p4 WHERE id_estudiante = @p5`
	result, err := r.db.ExecContext(ctx, query, estudiante.Nombre, estudiante.Apellido, estudiante.Email, estudiante.ClaseID, estudiante.ID)
	if err != nil {
		return fmt.Errorf("actualizar estudiante: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("estudiante %d no existe", estudiante.ID)
	}

	return nil
}

func (r *EstudianteRepository) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	result, err := r.db.ExecContext(ctx, `DELETE FROM dbo.Estudiantes WHERE id_estudiante = @p1`, id)
	if err != nil {
		return fmt.Errorf("eliminar estudiante: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("estudiante %d no existe", id)
	}

	return nil
}
