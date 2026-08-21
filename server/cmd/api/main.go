package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings" // 🟢 NUEVO: Importamos la librería para manipular textos

	"github.com/MaxAcosta-30/inventory-saas/server/internal/store"
)

// 🟢 NUEVA FUNCIÓN: Corta la basura de rastreo de Amazon
func cleanAmazonURL(rawURL string) string {
	cleanURL := rawURL
	// 1. Cortamos todo lo que esté después de un "?"
	if idx := strings.Index(cleanURL, "?"); idx != -1 {
		cleanURL = cleanURL[:idx]
	}
	// 2. Por si acaso, cortamos rastreadores que usan "ref="
	if idx := strings.Index(cleanURL, "ref="); idx != -1 {
		cleanURL = cleanURL[:idx]
	}
	return cleanURL
}

func main() {
	log.Println("Iniciando API...")

	storage, err := store.NewStorage()
	if err != nil {
		log.Fatalf("Error fatal DB: %v", err)
	}
	defer storage.Db.Close()

	http.HandleFunc("/api/prices", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method == http.MethodPost {
			var body struct {
				URL string `json:"url"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, `{"error": "Datos inválidos"}`, http.StatusBadRequest)
				return
			}

			// 🟢 APLICAMOS LA LIMPIEZA ANTES DE GUARDAR
			urlLimpia := cleanAmazonURL(body.URL)
			log.Printf("🧹 URL original: %s", body.URL)
			log.Printf("✨ URL limpia: %s", urlLimpia)

			if err := storage.AddPendingProduct(urlLimpia); err != nil {
				log.Println("Error DB:", err)
				http.Error(w, `{"error": "Error guardando en DB"}`, http.StatusInternalServerError)
				return
			}

			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
			return
		}

		if r.Method == http.MethodGet {
			products, err := storage.GetLatestPrices()
			if err != nil {
				http.Error(w, `{"error": "Error interno"}`, http.StatusInternalServerError)
				return
			}
			json.NewEncoder(w).Encode(products)
			return
		}

		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
	})

	port := ":8080"
	log.Printf("API lista en el puerto %s", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Error iniciando: %v", err)
	}
}
