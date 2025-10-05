package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/MuzakkirJamal/go-bookstore/pkg/routes"
	"github.com/gorilla/mux"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

func main() {
	r := mux.NewRouter()
	routes.RegisterBookstoreRoutes(r)
	http.Handle("/", r)
	fmt.Println("✅ Database connected successfully!")
	fmt.Println("🚀 Server started on port 9010...")
	log.Fatal(http.ListenAndServe(":9010", r))
}
