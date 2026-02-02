package database

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Conn *pgxpool.Pool

func Init() {
	var err error
	Conn, err = pgxpool.New(context.Background(), "postgres://user:password@localhost:5432/mydb")
	if err != nil {
		log.Fatal("Cannot connect to DB:", err)
	}
	log.Println("DB connected ✅")
}
