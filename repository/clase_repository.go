package repository

import (
	"context"
	"database/sql"
	"fmt"

	"crud-golang/models"
)

type ClaseRepository struct {
	db *sql.DB
}

func NewClaseRepository(db *sql.DB) *ClaseRepository {
	return &ClaseRepository{db: db}
}

func (r *ClaseRepository) Create(clase models.Clase) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	query := `INSERT INTO dbo.Clases (nombre, descripcion, id_profesor) OUTPUT INSERTED.id_clase VALUES (@p1, @p2, @p3)`
	var id int
	if err := r.db.QueryRowContext(ctx, query, clase.Nombre, clase.Descripcion, clase.ProfesorID).Scan(&id); err != nil {
		return 0, fmt.Errorf("crear clase: %w", err)
	}

	return id, nil
}

func (r *ClaseRepository) GetAll() ([]models.Clase, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	rows, err := r.db.QueryContext(ctx, `SELECT id_clase, nombre, descripcion, id_profesor FROM dbo.Clases ORDER BY id_clase`)
	if err != nil {
		return nil, fmt.Errorf("listar clases: %w", err)
	}
	defer rows.Close()

	var clases []models.Clase
	for rows.Next() {
		var c models.Clase
		if err := rows.Scan(&c.ID, &c.Nombre, &c.Descripcion, &c.ProfesorID); err != nil {
			return nil, err
		}
		clases = append(clases, c)
	}

	return clases, rows.Err()
}

func (r *ClaseRepository) Update(clase models.Clase) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	query := `UPDATE dbo.Clases SET nombre = @p1, descripcion = @p2, id_profesor = @p3 WHERE id_clase = @p4`
	result, err := r.db.ExecContext(ctx, query, clase.Nombre, clase.Descripcion, clase.ProfesorID, clase.ID)
	if err != nil {
		return fmt.Errorf("actualizar clase: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("clase %d no existe", clase.ID)
	}

	return nil
}

func (r *ClaseRepository) Delete(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	result, err := r.db.ExecContext(ctx, `DELETE FROM dbo.Clases WHERE id_clase = @p1`, id)
	if err != nil {
		return fmt.Errorf("eliminar clase: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("clase %d no existe", id)
	}

	return nil
}
