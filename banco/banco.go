package banco

import (
	"database/sql"

	_ "github.com/lib/pq"
)

// Conectar Abre a conexão com o banco de dados
func Conectar() (*sql.DB, error) {

	stringConexao := "postgres://golang:golang@localhost:5432/Devbook?sslmode=disable&TimeZone=America%2FSao_Paulo"
	db, erro := sql.Open("postgres", stringConexao)
	if erro != nil {
		return nil, erro
	}

	if erro = db.Ping(); erro != nil {
		return nil, erro
	}

	return db, nil

}