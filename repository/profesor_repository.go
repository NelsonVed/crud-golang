package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"crud-golang/models"
)

const timeout = 5 * time.Second

type ProfesorRepository struct {
	db *sql.DB
}

func NewProfesorRepository(db *sql.DB) *ProfesorRepository {
	return &ProfesorRepository{db: db}
}

func (r *ProfesorRepository) Create(profesor models.Profesor) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	query := `INSERT INTO dbo.Profesores (nombre, apellido, email) OUTPUT INSERTED.id_profesor VALUES (@p1, @p2, @p3)`

	var id int
	if err := r.db.QueryRowContext(ctx, query, profesor.Nombre, profesor.Apellido, profesor.Email).Scan(&id); err != nil {
		return 0, fmt.Errorf("crear profesor: %w", err)
	}

	return id, nil
}

func (r *ProfesorRepository) GetAll() ([]models.Profesor, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	rows, err := r.db.QueryContext(ctx, `SELECT id_profesor, nombre, apellido, email FROM dbo.Profesores ORDER BY id_profesor`)
	if err != nil {
		return nil, fmt.Errorf("listar profesores: %w", err)
	}
	defer rows.Close()

	var profesores []models.Profesor
	for rows.Next() {
		var p models.Profesor
		if err := rows.Scan(&p.ID, &p.Nombre, &p.Apellido, &p.Email); err != nil {
			return nil, err
		}
		profesores = append(profesores, p)
	}

	return profesores, rows.Err()
}

func (r *ProfesorRepository) GetByID(id int) (models.Profesor, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var profesor models.Profesor
	err := r.db.QueryRowContext(ctx, `SELECT id_profesor, nombre, apellido, email FROM dbo.Profesores WHERE id_profesor = @p1`, id).
		Scan(&profesor.ID, &profesor.Nombre, &profesor.Apellido, &profesor.Email)

	if err != nil {
		if err == sql.ErrNoRows {
			return profesor, fmt.Errorf("profesor %d no encontrado", id)
		}
		return profesor, err
	}

	return profesor, nil
}

func (r *ProfesorRepository) Update(profesor models.Profesor) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	query := `UPDATE dbo.Profesores SET nombre = @p1, apellido = @p2, email = @p3 WHERE id_profesor = @p4`
	result, err := r.db.ExecContext(ctx, query, profesor.Nombre, profesor.Apellido, profesor.Email, profesor.ID)
	if err != nil {
		return fmt.Errorf("actualizar profesor: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("profesor %d no existe", profesor.ID)
	}

	return nil
}

func (r *ProfesorRepository) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	result, err := r.db.ExecContext(ctx, `DELETE FROM dbo.Profesores WHERE id_profesor = @p1`, id)
	if err != nil {
		return fmt.Errorf("eliminar profesor: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("profesor %d no existe", id)
	}

	return nil
}
