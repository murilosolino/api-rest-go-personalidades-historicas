package database

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB       *gorm.DB
	err      error
	host     string = "localhost"
	user     string = "root"
	password string = "root"
	dbname   string = "root"
	port     string = "5432"
)

func CreateConnection() *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=America/Sao_Paulo", host, user, password, dbname, port)
	DB, err = gorm.Open(postgres.Open(dsn))
	if err != nil {
		log.Panic("ERRO AO CONECTAR COM BANCO DE DADOS:", err)
	}
	log.Println("Banco de dados conectado com sucesso")
	return DB
}
