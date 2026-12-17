package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/internal/models"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/pkg/errs"
)

type movieRepository struct {
	pool *pgxpool.Pool
}

func NewMovieRepository(pool *pgxpool.Pool) MovieRepository {
	return &movieRepository{pool: pool}
}

func (r *movieRepository) Create(ctx context.Context, m *models.Movie) (int64, error) {
	var id int64
	const query = `INSERT INTO movies (title, description, duration, age_limit, created_at, updated_at)
              VALUES ($1, $2, $3, $4, NOW(), NOW()) RETURNING id`
	err := r.pool.QueryRow(ctx, query, m.Title, m.Description, m.Duration, m.AgeLimit).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert movie: %w", err)
	}
	return id, nil
}

func (r *movieRepository) GetByID(ctx context.Context, id int64) (*models.Movie, error) {
	m := &models.Movie{}
	const query = `SELECT id, title, description, duration, age_limit, created_at, updated_at FROM movies WHERE id = $1`
	err := r.pool.QueryRow(ctx, query, id).Scan(&m.ID, &m.Title, &m.Description, &m.Duration, &m.AgeLimit, &m.CreatedAt, &m.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errs.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("select movie: %w", err)
	}
	return m, nil
}

func (r *movieRepository) Update(ctx context.Context, m *models.Movie) error {
	const query = `UPDATE movies SET title=$1, description=$2, duration=$3, age_limit=$4, updated_at=NOW() WHERE id=$5`
	tag, err := r.pool.Exec(ctx, query, m.Title, m.Description, m.Duration, m.AgeLimit, m.ID)
	if err != nil {
		return fmt.Errorf("update movie: %w", err)
	}
	// Ни одна строка не изменилась — фильма с таким id нет.
	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *movieRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM movies WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete movie: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *movieRepository) GetAll(ctx context.Context) ([]*models.Movie, error) {
	const query = `SELECT id, title, description, duration, age_limit, created_at, updated_at FROM movies ORDER BY id`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("select movies: %w", err)
	}
	defer rows.Close()

	movies := make([]*models.Movie, 0)
	for rows.Next() {
		m := &models.Movie{}
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &m.Duration, &m.AgeLimit, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan movie: %w", err)
		}
		movies = append(movies, m)
	}
	// Ошибка могла случиться посреди чтения строк — её видно только через rows.Err().
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate movies: %w", err)
	}
	return movies, nil
}
