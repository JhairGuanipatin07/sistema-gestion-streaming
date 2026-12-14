package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sistema-streaming/streaming"
	"strconv"
	"strings"
)

func responderJSON(w http.ResponseWriter, codigo int, datos any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	_ = json.NewEncoder(w).Encode(datos)
}

func main() {
	gestor := streaming.NuevoGestorStreaming()
	defer gestor.Cerrar()

	// Datos base iniciales
	_, _ = gestor.RegistrarPelicula(1, "Interestelar", "Ciencia Ficción", 4.50)
	_, _ = gestor.RegistrarSerie(1, "Dark", 3, 2.00)
	_, _ = gestor.RegistrarUsuario(1, "Jhair Guanipatin", "Estándar")

	// 1. Listar películas (GET /api/peliculas)
	http.HandleFunc("/api/peliculas", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "método no permitido"})
			return
		}
		responderJSON(w, http.StatusOK, gestor.ListarPeliculas())
	})

	// 2. Registrar película (POST /api/peliculas/crear)
	http.HandleFunc("/api/peliculas/crear", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "método no permitido"})
			return
		}
		var req struct {
			ID         int     `json:"id"`
			Titulo     string  `json:"titulo"`
			Genero     string  `json:"genero"`
			PrecioBase float64 `json:"precio_base"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}
		p, err := gestor.RegistrarPelicula(req.ID, req.Titulo, req.Genero, req.PrecioBase)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		responderJSON(w, http.StatusCreated, p)
	})

	// 3. Actualizar precio de película (PUT / POST /api/peliculas/precio)
	http.HandleFunc("/api/peliculas/precio", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut && r.Method != http.MethodPost {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "método no permitido"})
			return
		}
		var req struct {
			ID          int     `json:"id"`
			NuevoPrecio float64 `json:"nuevo_precio"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}
		p, err := gestor.ActualizarPrecioPelicula(req.ID, req.NuevoPrecio)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, p)
	})

	// 4. Eliminar película (DELETE / GET /api/peliculas/eliminar?id=...)
	http.HandleFunc("/api/peliculas/eliminar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete && r.Method != http.MethodGet {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "método no permitido"})
			return
		}
		id, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("id")))
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "parámetro id inválido"})
			return
		}
		if err := gestor.EliminarPelicula(id); err != nil {
			responderJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		responderJSON(w, http.StatusOK, map[string]string{"mensaje": "película eliminada"})
	})

	// 5. Listar series (GET /api/series)
	http.HandleFunc("/api/series", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "método no permitido"})
			return
		}
		responderJSON(w, http.StatusOK, gestor.ListarSeries())
	})

	// 6. Registrar serie (POST /api/series/crear)
	http.HandleFunc("/api/series/crear", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "método no permitido"})
			return
		}
		var req struct {
			ID         int     `json:"id"`
			Titulo     string  `json:"titulo"`
			Temporadas int     `json:"temporadas"`
			CostoTemp  float64 `json:"costo_temporada"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}
		s, err := gestor.RegistrarSerie(req.ID, req.Titulo, req.Temporadas, req.CostoTemp)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		responderJSON(w, http.StatusCreated, s)
	})

	// 7. Registrar usuario (POST /api/usuarios/registrar)
	http.HandleFunc("/api/usuarios/registrar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "método no permitido"})
			return
		}
		var req struct {
			ID     int    `json:"id"`
			Nombre string `json:"nombre"`
			Plan   string `json:"plan"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
			return
		}
		u, err := gestor.RegistrarUsuario(req.ID, req.Nombre, req.Plan)
		if err != nil {
			responderJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		responderJSON(w, http.StatusCreated, u)
	})

	// 8. Registrar / listar reproducciones (POST y GET /api/reproducciones)
	http.HandleFunc("/api/reproducciones", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			responderJSON(w, http.StatusOK, gestor.ListarReproducciones())
		case http.MethodPost:
			var req struct {
				UsuarioID   int    `json:"usuario_id"`
				Tipo        string `json:"tipo"`
				ContenidoID int    `json:"contenido_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				responderJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
				return
			}
			reg, err := gestor.RegistrarReproduccion(req.UsuarioID, req.Tipo, req.ContenidoID)
			if err != nil {
				responderJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			responderJSON(w, http.StatusCreated, reg)
		default:
			responderJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "método no permitido"})
		}
	})

	fmt.Println("Servidor activo en http://localhost:8080")
	_ = http.ListenAndServe(":8080", nil)
}
