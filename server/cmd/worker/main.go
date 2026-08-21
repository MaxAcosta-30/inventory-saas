package main

import (
	"log"
	"strings"
	"time"

	"github.com/MaxAcosta-30/inventory-saas/server/internal/store"
	"github.com/gocolly/colly/v2"
)

func main() {
	log.Println("Conectando a la Base de Datos...")
	db, err := store.NewStorage()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Db.Close()

	// EL CICLO INFINITO EMPIEZA AQUÍ
	for {
		log.Println("=======================================")
		log.Println("DESPERTANDO AL ROBOT SCRAPER...")

		urls, err := db.GetAllUrls()
		if err != nil {
			log.Println("Error obteniendo URLs:", err)
		} else if len(urls) == 0 {
			log.Println("💤 No hay productos. Nada que escanear.")
		} else {
			// Configuramos el robot (lo creamos de nuevo en cada ciclo para tenerlo "limpio")
			c := colly.NewCollector(
				colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) Chrome/120.0.0.0"),
			)

			c.OnHTML("#productTitle", func(e *colly.HTMLElement) {
				e.Request.Ctx.Put("name", strings.TrimSpace(e.Text))
			})

			c.OnHTML(".a-price-whole", func(e *colly.HTMLElement) {
				e.Request.Ctx.Put("price", strings.TrimSpace(e.Text))
			})

			c.OnScraped(func(r *colly.Response) {
				name := r.Ctx.Get("name")
				price := r.Ctx.Get("price")
				url := r.Request.URL.String()

				if name != "" && price != "" {
					log.Printf("ACTUALIZADO: %s a $%s", name[:20]+"...", price)
					db.SavePrice(name, url, price)
				} else {
					log.Printf("Sin datos en: %s", url)
				}
			})

			// Visitamos todos los links
			for _, u := range urls {
				log.Println("Escaneando:", u)
				c.Visit(u)
				time.Sleep(2 * time.Second) // Respiro para Amazon
			}
		}

		// 	EL CRON JOB: Aquí le decimos cuánto tiempo dormir
		// Para probarlo ahora mismo, lo puse en 1 MINUTO.
		// Cuando veas que funciona, cámbialo a: 6 * time.Hour
		log.Println("Ronda terminada. A mimir por 1 minuto...")
		time.Sleep(1 * time.Minute)
	}
}
