package streaming

import (
	"errors"
	"fmt"
	"strings"
)

// Pelicula representa una película del catálogo con serialización JSON.
type Pelicula struct {
	ID         int     `json:"id"`
	Titulo     string  `json:"titulo"`
	Genero     string  `json:"genero"`
	PrecioBase float64 `json:"precio_base"`
	Disponible bool    `json:"disponible"`
}

// Serie representa una serie por temporadas con serialización JSON.
type Serie struct {
	ID         int     `json:"id"`
	Titulo     string  `json:"titulo"`
	Temporadas int     `json:"temporadas"`
	CostoTemp  float64 `json:"costo_temporada"`
	Disponible bool    `json:"disponible"`
}

// Usuario representa un suscriptor de la plataforma.
type Usuario struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
	Plan   string `json:"plan"`
	Activo bool   `json:"activo"`
}

// RegistroReproduccion guarda el resultado de una reproducción o alquiler.
type RegistroReproduccion struct {
	ID           int     `json:"id"`
	UsuarioID    int     `json:"usuario_id"`
	Tipo         string  `json:"tipo"`
	ContenidoID  int     `json:"contenido_id"`
	CostoCalculo float64 `json:"costo_calculo"`
	Estado       string  `json:"estado"`
}

// NuevaPelicula valida y construye una Pelicula.
func NuevaPelicula(id int, titulo, genero string, precio float64) (*Pelicula, error) {
	if id <= 0 {
		return nil, errors.New("el ID de la película debe ser mayor a cero")
	}
	if strings.TrimSpace(titulo) == "" {
		return nil, errors.New("el título de la película no puede estar vacío")
	}
	if strings.TrimSpace(genero) == "" {
		genero = "General"
	}
	if precio < 0 {
		return nil, errors.New("el precio base no puede ser negativo")
	}
	return &Pelicula{
		ID:         id,
		Titulo:     strings.TrimSpace(titulo),
		Genero:     strings.TrimSpace(genero),
		PrecioBase: precio,
		Disponible: true,
	}, nil
}

// ObtenerDetalle implementa Reproducible para Pelicula.
func (p Pelicula) ObtenerDetalle() string {
	return fmt.Sprintf("[Película #%d] %s (%s)", p.ID, p.Titulo, p.Genero)
}

// CalcularCostoAlquiler aplica un 15% por gestión de plataforma.
func (p Pelicula) CalcularCostoAlquiler() float64 {
	return p.PrecioBase * 1.15
}

// NuevaSerie valida y construye una Serie.
func NuevaSerie(id int, titulo string, temporadas int, costoTemp float64) (*Serie, error) {
	if id <= 0 {
		return nil, errors.New("el ID de la serie debe ser mayor a cero")
	}
	if strings.TrimSpace(titulo) == "" {
		return nil, errors.New("el título de la serie no puede estar vacío")
	}
	if temporadas <= 0 {
		return nil, errors.New("el número de temporadas debe ser mayor a cero")
	}
	if costoTemp < 0 {
		return nil, errors.New("el costo por temporada no puede ser negativo")
	}
	return &Serie{
		ID:         id,
		Titulo:     strings.TrimSpace(titulo),
		Temporadas: temporadas,
		CostoTemp:  costoTemp,
		Disponible: true,
	}, nil
}

// ObtenerDetalle implementa Reproducible para Serie.
func (s Serie) ObtenerDetalle() string {
	return fmt.Sprintf("[Serie #%d] %s (%d temporadas)", s.ID, s.Titulo, s.Temporadas)
}

// CalcularCostoAlquiler multiplica temporadas por costo por temporada.
func (s Serie) CalcularCostoAlquiler() float64 {
	return float64(s.Temporadas) * s.CostoTemp
}

// NuevoUsuario valida y construye un Usuario.
func NuevoUsuario(id int, nombre, plan string) (*Usuario, error) {
	if id <= 0 {
		return nil, errors.New("el ID del usuario debe ser mayor a cero")
	}
	if strings.TrimSpace(nombre) == "" {
		return nil, errors.New("el nombre del usuario no puede estar vacío")
	}
	if strings.TrimSpace(plan) == "" {
		plan = "Básico"
	}
	return &Usuario{
		ID:     id,
		Nombre: strings.TrimSpace(nombre),
		Plan:   strings.TrimSpace(plan),
		Activo: true,
	}, nil
}
