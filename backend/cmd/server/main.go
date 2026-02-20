package main

import (
	"database/sql"
	"log"
	"net"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	apptodo "github.com/riedel/ztue/internal/application/todo"
	"github.com/riedel/ztue/internal/db"
	grpchandler "github.com/riedel/ztue/internal/infrastructure/grpc"
	pb "github.com/riedel/ztue/internal/infrastructure/grpc/pb/ztue/v1"
	"github.com/riedel/ztue/internal/infrastructure/persistence"

	_ "modernc.org/sqlite"
)

func main() {
	dbPath := getenv("ZTUE_DB_PATH", "/data/ztue.db")
	addr := getenv("ZTUE_ADDR", ":50051")

	sqlDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer sqlDB.Close()

	if err := db.Migrate(sqlDB); err != nil {
		log.Fatalf("migrate database: %v", err)
	}

	const defaultUserID = "user-1"
	if _, err := sqlDB.Exec(`INSERT OR IGNORE INTO users (id) VALUES (?)`, defaultUserID); err != nil {
		log.Fatalf("seed default user: %v", err)
	}

	listRepo := persistence.NewSQLiteListRepository(sqlDB)
	todoRepo := persistence.NewSQLiteTodoRepository(sqlDB)
	svc := apptodo.NewService(listRepo, todoRepo)
	handler := grpchandler.NewHandler(svc)

	grpcServer := grpc.NewServer()
	pb.RegisterTodoServiceServer(grpcServer, handler)
	reflection.Register(grpcServer)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("listen %s: %v", addr, err)
	}

	log.Printf("ztue gRPC server listening on %s", addr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
