package main

import (
	"crud-golang/config"
	"crud-golang/console"
	"crud-golang/db"
	"fmt"
	"log"
)

func main() {
	fmt.Println("Inicializando conexión con SQL Server...")

	cfg := config.LoadDBConfig()
	sqlDB, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("Error conectando a la base de datos: %v", err)
	}
	defer sqlDB.Close()

	fmt.Println("Conexión exitosa. Bienvenido al CRUD de EscuelaDB.")

	menu := console.NewMenu(sqlDB)
	menu.Start()
}
