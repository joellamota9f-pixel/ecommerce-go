package main

import (
	"log"
	"net/http"
	"time"

	"ecommerce-go/api"
	"ecommerce-go/catalogo"
)

// servirWeb inicia los servicios web (Unidad 4) sobre el mismo catálogo que usa el menú.
func servirWeb(cat *catalogo.Catalogo, puerto string) error {
	srv := &http.Server{
		Addr:              ":" + puerto,
		Handler:           api.NuevoServidor(cat).Rutas(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Servicios web listos en http://localhost:%s/api/salud", puerto)
	return srv.ListenAndServe()
}
