package store

import (
	"database/sql"
	"fmt"
	"log" // <- FALTABA ESTO
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Storage struct {
	Db *sql.DB
}

func NewStorage() (*Storage, error) {
	// 1. Buscamos si Docker nos inyectó la ruta
	connStr := os.Getenv("DATABASE_URL")

	// 2. Si está vacía, asumimos que estás corriendo local en VS Code
	if connStr == "" {
		log.Println("Usando conexión local por defecto")
		connStr = "postgres://max_admin:secret_password@localhost:5432/price_monitor?sslmode=disable"
	} else {
		log.Println("Conexión inyectada por Docker detectada")
	}

	// 3. Abrimos la conexión con la cadena ganadora
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		return nil, err
	}

	// 4. Verificamos que Postgres esté vivo
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &Storage{Db: db}, nil
}

// SavePrice crea el producto si es nuevo y guarda el precio
func (s *Storage) SavePrice(productName, productUrl, priceStr string) error {
	// Limpia precio
	cleanPrice := strings.ReplaceAll(priceStr, "$", "")
	cleanPrice = strings.ReplaceAll(cleanPrice, ",", "")
	cleanPrice = strings.TrimSpace(cleanPrice)

	tx, err := s.Db.Begin()
	if err != nil {
		return err
	}

	// Insertar Producto
	var productID string
	queryProduct := `
        INSERT INTO products (name, url, target_price) 
        VALUES ($1, $2, 0) 
        ON CONFLICT (url) DO UPDATE SET name = EXCLUDED.name
        RETURNING id`

	err = tx.QueryRow(queryProduct, productName, productUrl).Scan(&productID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error guardando producto: %w", err)
	}

	// Insertar Historial de Precio
	queryHistory := `INSERT INTO price_history (product_id, price) VALUES ($1, $2)`
	_, err = tx.Exec(queryHistory, productID, cleanPrice)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error guardando historial: %w", err)
	}

	return tx.Commit()
}

// ProductDTO representa cómo enviaremos la información a la API web
type ProductDTO struct {
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Price     float64   `json:"price"`
	ScrapedAt time.Time `json:"scraped_at"`
}

// GetLatestPrices lee los datos de la base de datos
func (s *Storage) GetLatestPrices() ([]ProductDTO, error) {
	query := `
        SELECT p.name, p.url, h.price, h.scraped_at
        FROM products p
        JOIN price_history h ON p.id = h.product_id
        ORDER BY h.scraped_at DESC
        LIMIT 10;
    `

	rows, err := s.Db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error en la consulta de precios: %w", err)
	}
	defer rows.Close()

	var products []ProductDTO

	for rows.Next() {
		var p ProductDTO
		if err := rows.Scan(&p.Name, &p.URL, &p.Price, &p.ScrapedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	return products, nil

}

// AddPendingProduct recibe una URL del frontend y la guarda en la base de datos
func (s *Storage) AddPendingProduct(productUrl string) error {
	tx, err := s.Db.Begin()
	if err != nil {
		return err
	}

	// 1. Guardamos el producto con un nombre temporal
	var productID string
	queryProduct := `
        INSERT INTO products (name, url, target_price) 
        VALUES ('⏳ Pendiente de escaneo...', $1, 0) 
        ON CONFLICT (url) DO UPDATE SET url = EXCLUDED.url
        RETURNING id`

	err = tx.QueryRow(queryProduct, productUrl).Scan(&productID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error agregando producto pendiente: %w", err)
	}

	// 2. Le ponemos un precio de $0 inicial para que Next.js pueda mostrarlo
	queryHistory := `INSERT INTO price_history (product_id, price) VALUES ($1, 0)`
	_, err = tx.Exec(queryHistory, productID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("error iniciando historial: %w", err)
	}

	return tx.Commit()
}

// GetAllUrls lee todas las URLs que están en la base de datos
func (s *Storage) GetAllUrls() ([]string, error) {
	query := `SELECT url FROM products`
	rows, err := s.Db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo urls: %w", err)
	}
	defer rows.Close()

	var urls []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		urls = append(urls, u)
	}
	return urls, nil
}
