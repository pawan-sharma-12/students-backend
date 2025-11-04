package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pawan-sharma-12/students-api/internal/config"
	"github.com/pawan-sharma-12/students-api/internal/http/handlers/student"
	"github.com/pawan-sharma-12/students-api/internal/storage/sqlite"
)

func main(){
		//config setup 
		cfg := config.MustLoad()
		
		//database
		storage, err:= sqlite.New(cfg)
		if err != nil {	
			log.Fatal("Failed to connect to database: ", err.Error())
		}
		slog.Info("Connected to database successfully",slog.String("env", cfg.Env), slog.String("version", "1.0.0"))
		//router 
		router := http.NewServeMux()
		router.HandleFunc("POST /api/students", student.New(storage))
		router.HandleFunc("GET /api/students/{id}", student.GetById(storage))
		router.HandleFunc("GET /api/students/", student.GetList(storage))
		//server setup 
		server := http.Server {
			Addr : cfg.Http_server.Address,
			Handler: router,
		}
		slog.Info("Server started on : ", slog.String("address",cfg.Address))
		fmt.Println("Server started on ", cfg.Http_server.Address)
		done := make(chan os.Signal, 1)
		signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
		go func() {
			//graceful shutdown logic 
			err := server.ListenAndServe()
			if err != nil{
			log.Fatal("Failed to start server: ", err.Error())
		}
		}()

		<-done 
		
		slog.Info("Server shutting down...")
		ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
		defer cancel()
		if err := server.Shutdown(ctx) ; err != nil {
			slog.Error("Failed to shutdown server", slog.String("error : ", err.Error()))
		}
		slog.Info("Server shutdown successfully!")

}
