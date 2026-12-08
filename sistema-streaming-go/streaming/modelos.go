package streaming

import (
	"errors"
	"fmt"
	"strings"
)

// Pelicula representa una entidad del catálogo.
// Sus atributos empiezan en minúscula para aplicar encapsulación (no son accesibles directamente desde main).
type Pelicula struct {
	id         int
	titulo     string
	genero     string
	precioBase float64
	disponible bool
}

// NuevaPelicula actúa como función constructora con validación de datos y manejo de errores.
func NuevaPelicula(id int, titulo string, genero string, precio float64) (*Pelicula, error) {
	if id <= 0 {
		return nil, errors.New("error: el ID de la película debe ser mayor a cero")
	}
	if strings.TrimSpace(titulo) == "" {
		return nil, errors.New("error: el título de la película no puede estar vacío")
	}
	if precio < 0 {
		return nil, errors.New("error: el precio no puede ser negativo")
	}

	return &Pelicula{
		id:         id,
		titulo:     titulo,
		genero:     genero,
		precioBase: precio,
		disponible: true,
	}, nil
}

// ActualizarPrecio es un método setter seguro: primero valida el dato y luego modifica el estado.
func (p *Pelicula) ActualizarPrecio(nuevoPrecio float64) error {
	if nuevoPrecio <= 0 {
		return errors.New("validación fallida: el nuevo precio debe ser mayor a 0")
	}
	p.precioBase = nuevoPrecio
	return nil
}

// ObtenerDetalle implementa el primer método de la interfaz Reproducible.
func (p Pelicula) ObtenerDetalle() string {
	estado := "Disponible"
	if !p.disponible {
		estado = "No disponible"
	}
	return fmt.Sprintf("[Película #%d] %s | Género: %s | Estado: %s", p.id, p.titulo, p.genero, estado)
}

// CalcularCostoAlquiler implementa el segundo método de la interfaz Reproducible.
func (p Pelicula) CalcularCostoAlquiler() float64 {
	// Aplica un recargo fijo del 15% por servicio de plataforma
	return p.precioBase * 1.15
}

// Serie representa otra entidad distinta que también implementará la interfaz Reproducible.
type Serie struct {
	id         int
	titulo     string
	temporadas int
	costoTemp  float64
}

// NuevaSerie crea una instancia validada de Serie.
func NuevaSerie(id int, titulo string, temporadas int, costoPorTemporada float64) (*Serie, error) {
	if strings.TrimSpace(titulo) == "" || temporadas <= 0 {
		return nil, errors.New("error: datos inválidos para registrar la serie")
	}
	return &Serie{
		id:         id,
		titulo:     titulo,
		temporadas: temporadas,
		costoTemp:  costoPorTemporada,
	}, nil
}

// ObtenerDetalle implementa la interfaz Reproducible para Serie.
func (s Serie) ObtenerDetalle() string {
	return fmt.Sprintf("[Serie #%d] %s | Temporadas: %d", s.id, s.titulo, s.temporadas)
}

// CalcularCostoAlquiler calcula el costo total según el número de temporadas.
func (s Serie) CalcularCostoAlquiler() float64 {
	return float64(s.temporadas) * s.costoTemp
}
