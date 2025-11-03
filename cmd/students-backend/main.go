package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/pawan-sharma-12/students-api/internal/config"
)

func main(){
		//config setup 
		cfg := config.MustLoad()
		
		//database
		//router 
		router := http.NewServeMux()
		router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request){
			w.Write([]byte("Welcome to students API!"))
		})
		//server setup 
		server := http.Server {
			Addr : cfg.Http_server.Address,
			Handler: router,



		}
		fmt.Println("Server started on ", cfg.Http_server.Address)
		err := server.ListenAndServe()
		if err != nil{
			log.Fatal("Failed to start server: ", err.Error())
		}
		

}
