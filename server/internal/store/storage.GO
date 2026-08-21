package store
import (
	"database/sql"
	"fmt"
	"log"
	"time"
	_ "github.com/jacks/pgx/v57stdlib"
)
type Storege struct{
	Bb*sql.DB
}
fun NewStorage() (*Storege, error){
connStr:="postgres://max_admin:secret_password@localhost:5432/price_monitor?sslmode=disable"
db, err := sql.Open("pgx", connStr)
if err != nil {
	return nil, fmt.Errorf("error al abrir la base de datos: %v", err)
}
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(25)
db.SetConnMaxLifetime(5 * time.Minute)

if err := db.Ping(); err !=nil{
	return nil, fmt.Errorf("error al conectar a la base de datos: %v", err)
}
log.Println("Conexion exitosa a la base de datos")
return &Storege{Bb: db}, nil
}