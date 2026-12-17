package service

import (
	"context"
	"errors"
	"testing"

	"github.com/s-usmonalizoda25/movieServiceCinemaProject/internal/models"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/pkg/errs"
	"go.uber.org/zap"
)

// fakeRepo — хранилище фильмов в памяти.
type fakeRepo struct {
	movies map[int64]*models.Movie
	nextID int64
	fail   error // если задано, любой вызов возвращает эту ошибку
}

func newFakeRepo() *fakeRepo { return &fakeRepo{movies: map[int64]*models.Movie{}, nextID: 1} }

func (r *fakeRepo) Create(_ context.Context, m *models.Movie) (int64, error) {
	if r.fail != nil {
		return 0, r.fail
	}
	id := r.nextID
	r.nextID++
	cp := *m
	cp.ID = id
	r.movies[id] = &cp
	return id, nil
}

func (r *fakeRepo) GetByID(_ context.Context, id int64) (*models.Movie, error) {
	if r.fail != nil {
		return nil, r.fail
	}
	m, ok := r.movies[id]
	if !ok {
		return nil, errs.ErrNotFound
	}
	return m, nil
}

func (r *fakeRepo) Update(_ context.Context, m *models.Movie) error {
	if _, ok := r.movies[m.ID]; !ok {
		return errs.ErrNotFound
	}
	cp := *m
	r.movies[m.ID] = &cp
	return nil
}

func (r *fakeRepo) Delete(_ context.Context, id int64) error {
	if _, ok := r.movies[id]; !ok {
		return errs.ErrNotFound
	}
	delete(r.movies, id)
	return nil
}

func (r *fakeRepo) GetAll(context.Context) ([]*models.Movie, error) {
	out := make([]*models.Movie, 0, len(r.movies))
	for _, m := range r.movies {
		out = append(out, m)
	}
	return out, nil
}

func validMovie() *models.Movie {
	return &models.Movie{Title: "Интерстеллар", Description: "Фильм о космосе и времени", Duration: 169, AgeLimit: 12}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name   string
		modify func(m *models.Movie)
		want   error
	}{
		{"valid", func(*models.Movie) {}, nil},
		{"age limit 0 allowed", func(m *models.Movie) { m.AgeLimit = 0 }, nil},
		{"bad age limit", func(m *models.Movie) { m.AgeLimit = 99 }, errs.ErrInvalidAgeLimit},
		{"empty title", func(m *models.Movie) { m.Title = "   " }, errs.ErrTitleEmpty},
		{"zero duration", func(m *models.Movie) { m.Duration = 0 }, errs.ErrDurationInvalid},
		// 9 русских букв = 18 байт: по байтам прошло бы, по символам — нет.
		{"short cyrillic description", func(m *models.Movie) { m.Description = "Короткое!" }, errs.ErrDescriptionShort},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := validMovie()
			tt.modify(m)
			if err := validate(m); !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestUpdateMovie_ValidatesInput(t *testing.T) {
	svc := New(newFakeRepo(), zap.NewNop())
	id, err := svc.CreateMovie(context.Background(), validMovie())
	if err != nil {
		t.Fatal(err)
	}

	bad := validMovie()
	bad.ID = id
	bad.AgeLimit = 99
	if err := svc.UpdateMovie(context.Background(), bad); !errors.Is(err, errs.ErrInvalidAgeLimit) {
		t.Fatalf("update must validate input, got %v", err)
	}
}

func TestNotFoundIsNotInternal(t *testing.T) {
	svc := New(newFakeRepo(), zap.NewNop())
	ctx := context.Background()

	if _, err := svc.GetMovieByID(ctx, 404); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("get: want ErrNotFound, got %v", err)
	}
	m := validMovie()
	m.ID = 404
	if err := svc.UpdateMovie(ctx, m); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("update: want ErrNotFound, got %v", err)
	}
	if err := svc.DeleteMovie(ctx, 404); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("delete: want ErrNotFound, got %v", err)
	}
}

func TestDatabaseFailureIsInternal(t *testing.T) {
	repo := newFakeRepo()
	repo.fail = errors.New("connection refused")
	svc := New(repo, zap.NewNop())

	if _, err := svc.CreateMovie(context.Background(), validMovie()); !errors.Is(err, errs.ErrInternalServer) {
		t.Fatalf("want ErrInternalServer, got %v", err)
	}
}
