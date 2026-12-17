package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/s-usmonalizoda25/movieServiceCinemaProject/internal/models"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/internal/repository"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/pkg/errs"
	"go.uber.org/zap"
)

const minDescriptionLen = 10

// Допустимые возрастные ограничения.
var allowedAgeLimits = map[int32]bool{0: true, 6: true, 12: true, 16: true, 18: true, 21: true}

type MovieService interface {
	CreateMovie(ctx context.Context, m *models.Movie) (int64, error)
	GetMovieByID(ctx context.Context, id int64) (*models.Movie, error)
	UpdateMovie(ctx context.Context, m *models.Movie) error
	DeleteMovie(ctx context.Context, id int64) error
	GetAllMovies(ctx context.Context) ([]*models.Movie, error)
}

type Service struct {
	repo repository.MovieRepository
	log  *zap.Logger
}

func New(repo repository.MovieRepository, log *zap.Logger) *Service {
	return &Service{
		repo: repo,
		log:  log,
	}
}

// validate — общие правила для создания и обновления. Раньше Update их не проверял,
// и через него можно было записать, например, возрастное ограничение 99.
func validate(m *models.Movie) error {
	if !allowedAgeLimits[m.AgeLimit] {
		return errs.ErrInvalidAgeLimit
	}
	if strings.TrimSpace(m.Title) == "" {
		return errs.ErrTitleEmpty
	}
	if m.Duration <= 0 {
		return errs.ErrDurationInvalid
	}
	// Считаем символы, а не байты: иначе русское описание проходит проверку вдвое раньше.
	if utf8.RuneCountInString(strings.TrimSpace(m.Description)) < minDescriptionLen {
		return errs.ErrDescriptionShort
	}
	return nil
}

// wrap оставляет клиентские ошибки как есть, а остальные логирует и прячет за ErrInternalServer.
func (s *Service) wrap(msg string, err error, fields ...zap.Field) error {
	if errs.IsClientError(err) {
		return err
	}
	s.log.Error(msg, append(fields, zap.Error(err))...)
	return fmt.Errorf("%w: %v", errs.ErrInternalServer, err)
}

func (s *Service) CreateMovie(ctx context.Context, m *models.Movie) (int64, error) {
	if err := validate(m); err != nil {
		return 0, err
	}

	id, err := s.repo.Create(ctx, m)
	if err != nil {
		return 0, s.wrap(errs.MsgFailedCreate, err)
	}

	s.log.Info("movie successfully created", zap.Int64("id", id))
	return id, nil
}

func (s *Service) GetMovieByID(ctx context.Context, id int64) (*models.Movie, error) {
	m, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, s.wrap(errs.MsgFailedGet, err, zap.Int64("id", id))
	}
	return m, nil
}

func (s *Service) UpdateMovie(ctx context.Context, m *models.Movie) error {
	if err := validate(m); err != nil {
		return err
	}

	if err := s.repo.Update(ctx, m); err != nil {
		return s.wrap(errs.MsgFailedUpdate, err, zap.Int64("id", m.ID))
	}
	s.log.Info("movie updated", zap.Int64("id", m.ID))
	return nil
}

func (s *Service) DeleteMovie(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return s.wrap(errs.MsgFailedDelete, err, zap.Int64("id", id))
	}
	s.log.Info("movie deleted", zap.Int64("id", id))
	return nil
}

func (s *Service) GetAllMovies(ctx context.Context) ([]*models.Movie, error) {
	movies, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, s.wrap(errs.MsgFailedGet, err)
	}
	return movies, nil
}
