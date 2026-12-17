package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/internal/db"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/internal/logger"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/internal/repository"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/internal/server"
	"github.com/s-usmonalizoda25/movieServiceCinemaProject/internal/service"
	moviepb "github.com/s-usmonalizoda25/protoCinemaService/gen/movie"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {

	err := godotenv.Load("config/config.env")
	if err != nil {
		log.Println("config/config.env not found, using system environment variables")
	}

	myLogger := logger.New()
	defer myLogger.Sync()

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	dbPool, err := db.New(context.Background(), dsn)
	if err != nil {
		myLogger.Fatal("failed to connect to db and run migrations", zap.Error(err))
	}
	defer dbPool.Close()

	repo := repository.NewMovieRepository(dbPool)
	svc := service.New(repo, myLogger.Logger)
	movieServer := server.New(myLogger.Logger, svc)

	grpcServer := grpc.NewServer()
	moviepb.RegisterMovieServiceServer(grpcServer, movieServer)
	reflection.Register(grpcServer)

	port := os.Getenv("SERVER_PORT")
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		myLogger.Fatal("failed to listen", zap.Error(err))
	}

	go func() {
		myLogger.Info("server started", zap.String("port", port))
		if err := grpcServer.Serve(lis); err != nil {
			myLogger.Fatal("failed to serve", zap.Error(err))
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	myLogger.Info("shutting down server...")

	// GracefulStop ждёт текущие запросы; если они зависли — через 10 секунд обрываем.
	stopped := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		grpcServer.Stop()
	}
	myLogger.Info("server stopped")
}
