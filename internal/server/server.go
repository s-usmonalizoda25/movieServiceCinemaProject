package server

import (
	"context"
	"time"

	"github.com/s-usmonalizoda25/movieServiceCinemaProject/internal/models"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/internal/service"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/pkg/errs"
	pb "github.com/s-usmonalizoda25/protoCinemaService/gen/movie"
	"go.uber.org/zap"
)

type Server struct {
	pb.UnimplementedMovieServiceServer
	log *zap.Logger
	svc service.MovieService
}

func New(log *zap.Logger, svc service.MovieService) *Server {
	return &Server{
		log: log,
		svc: svc,
	}
}

func (s *Server) Create(ctx context.Context, req *pb.CreateMovieRequest) (*pb.CreateMovieResponse, error) {
	id, err := s.svc.CreateMovie(ctx, &models.Movie{
		Title:       req.Title,
		Description: req.Description,
		Duration:    req.Duration,
		AgeLimit:    req.AgeLimit,
	})
	if err != nil {
		return nil, s.handleError(errs.MsgFailedCreate, err)
	}
	return &pb.CreateMovieResponse{Id: id}, nil
}

func (s *Server) GetByID(ctx context.Context, req *pb.GetMovieRequest) (*pb.GetMovieResponse, error) {
	m, err := s.svc.GetMovieByID(ctx, req.Id)
	if err != nil {
		return nil, s.handleError(errs.MsgFailedGet, err)
	}
	return toPB(m), nil
}

// toPB переводит модель в ответ gRPC. Даты отдаём в RFC 3339, раньше эти поля были пустыми.
func toPB(m *models.Movie) *pb.GetMovieResponse {
	return &pb.GetMovieResponse{
		Id:          m.ID,
		Title:       m.Title,
		Description: m.Description,
		Duration:    m.Duration,
		AgeLimit:    m.AgeLimit,
		CreatedAt:   m.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   m.UpdatedAt.Format(time.RFC3339),
	}
}

func (s *Server) Update(ctx context.Context, req *pb.UpdateMovieRequest) (*pb.UpdateMovieResponse, error) {
	err := s.svc.UpdateMovie(ctx, &models.Movie{
		ID:          req.Id,
		Title:       req.Title,
		Description: req.Description,
		Duration:    req.Duration,
		AgeLimit:    req.AgeLimit,
	})
	if err != nil {
		return nil, s.handleError(errs.MsgFailedUpdate, err)
	}
	return &pb.UpdateMovieResponse{Code: 200, Message: "success"}, nil
}

func (s *Server) Delete(ctx context.Context, req *pb.DeleteMovieRequest) (*pb.DeleteMovieResponse, error) {
	err := s.svc.DeleteMovie(ctx, req.Id)
	if err != nil {
		return nil, s.handleError(errs.MsgFailedDelete, err)
	}
	return &pb.DeleteMovieResponse{Code: 200, Message: "success"}, nil
}

func (s *Server) List(ctx context.Context, req *pb.ListMovieRequest) (*pb.ListMovieResponse, error) {
	movies, err := s.svc.GetAllMovies(ctx)
	if err != nil {
		return nil, s.handleError(errs.MsgFailedGet, err)
	}

	pbMovies := make([]*pb.GetMovieResponse, 0, len(movies))
	for _, m := range movies {
		pbMovies = append(pbMovies, toPB(m))
	}
	return &pb.ListMovieResponse{Movies: pbMovies}, nil
}

func (s *Server) handleError(msg string, err error) error {
	// Ошибки клиента (не найден, неверные данные) — это не сбой, пишем их как Warn.
	if errs.IsClientError(err) {
		s.log.Warn(msg, zap.Error(err))
	} else {
		s.log.Error(msg, zap.Error(err))
	}
	return errs.MapToGRPC(err)
}
