package streaming

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

// GestorStreaming administra películas, series, usuarios, reproducciones y eventos concurrentes.
type GestorStreaming struct {
	mu             sync.Mutex
	peliculas      map[int]*Pelicula
	series         map[int]*Serie
	usuarios       map[int]*Usuario
	reproducciones []RegistroReproduccion
	eventosCanal   chan string
	wg             sync.WaitGroup
}

// NuevoGestorStreaming crea el servicio e inicia una goroutine consumidora de eventos.
func NuevoGestorStreaming() *GestorStreaming {
	g := &GestorStreaming{
		peliculas:      make(map[int]*Pelicula),
		series:         make(map[int]*Serie),
		usuarios:       make(map[int]*Usuario),
		reproducciones: make([]RegistroReproduccion, 0),
		eventosCanal:   make(chan string, 100),
	}

	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		for evento := range g.eventosCanal {
			fmt.Println("[Evento concurrente]:", evento)
		}
	}()

	return g
}

// Cerrar cierra el canal y espera a que termine la goroutine de eventos.
func (g *GestorStreaming) Cerrar() {
	close(g.eventosCanal)
	g.wg.Wait()
}

// RegistrarPelicula agrega una película validada y emite un evento al canal.
func (g *GestorStreaming) RegistrarPelicula(id int, titulo, genero string, precio float64) (*Pelicula, error) {
	p, err := NuevaPelicula(id, titulo, genero, precio)
	if err != nil {
		return nil, err
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if _, existe := g.peliculas[id]; existe {
		return nil, errors.New("ya existe una película con ese ID")
	}
	g.peliculas[id] = p
	g.eventosCanal <- fmt.Sprintf("Película registrada -> %s", p.ObtenerDetalle())
	return p, nil
}

// ListarPeliculas devuelve el catálogo de películas.
func (g *GestorStreaming) ListarPeliculas() []*Pelicula {
	g.mu.Lock()
	defer g.mu.Unlock()
	res := make([]*Pelicula, 0, len(g.peliculas))
	for _, p := range g.peliculas {
		res = append(res, p)
	}
	return res
}

// ActualizarPrecioPelicula modifica el precio base de una película existente.
func (g *GestorStreaming) ActualizarPrecioPelicula(id int, nuevoPrecio float64) (*Pelicula, error) {
	if nuevoPrecio < 0 {
		return nil, errors.New("el nuevo precio no puede ser negativo")
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	p, existe := g.peliculas[id]
	if !existe {
		return nil, errors.New("película no encontrada")
	}
	p.PrecioBase = nuevoPrecio
	g.eventosCanal <- fmt.Sprintf("Precio actualizado -> Película #%d a %.2f", id, nuevoPrecio)
	return p, nil
}

// EliminarPelicula elimina una película por ID.
func (g *GestorStreaming) EliminarPelicula(id int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, existe := g.peliculas[id]; !existe {
		return errors.New("película no encontrada")
	}
	delete(g.peliculas, id)
	g.eventosCanal <- fmt.Sprintf("Película eliminada -> #%d", id)
	return nil
}

// RegistrarSerie agrega una serie validada y emite un evento al canal.
func (g *GestorStreaming) RegistrarSerie(id int, titulo string, temporadas int, costoTemp float64) (*Serie, error) {
	s, err := NuevaSerie(id, titulo, temporadas, costoTemp)
	if err != nil {
		return nil, err
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if _, existe := g.series[id]; existe {
		return nil, errors.New("ya existe una serie con ese ID")
	}
	g.series[id] = s
	g.eventosCanal <- fmt.Sprintf("Serie registrada -> %s", s.ObtenerDetalle())
	return s, nil
}

// ListarSeries devuelve el catálogo de series.
func (g *GestorStreaming) ListarSeries() []*Serie {
	g.mu.Lock()
	defer g.mu.Unlock()
	res := make([]*Serie, 0, len(g.series))
	for _, s := range g.series {
		res = append(res, s)
	}
	return res
}

// RegistrarUsuario crea un usuario en el sistema.
func (g *GestorStreaming) RegistrarUsuario(id int, nombre, plan string) (*Usuario, error) {
	u, err := NuevoUsuario(id, nombre, plan)
	if err != nil {
		return nil, err
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	if _, existe := g.usuarios[id]; existe {
		return nil, errors.New("ya existe un usuario con ese ID")
	}
	g.usuarios[id] = u
	g.eventosCanal <- fmt.Sprintf("Usuario registrado -> %s (%s)", u.Nombre, u.Plan)
	return u, nil
}

// RegistrarReproduccion registra el inicio de reproducción usando la interfaz Reproducible.
func (g *GestorStreaming) RegistrarReproduccion(usuarioID int, tipo string, contenidoID int) (*RegistroReproduccion, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	u, okU := g.usuarios[usuarioID]
	if !okU || !u.Activo {
		return nil, errors.New("usuario no encontrado o inactivo")
	}

	var item Reproducible
	tipoNorm := strings.ToLower(strings.TrimSpace(tipo))
	switch tipoNorm {
	case "pelicula":
		p, ok := g.peliculas[contenidoID]
		if !ok || !p.Disponible {
			return nil, errors.New("película no disponible")
		}
		item = *p
	case "serie":
		s, ok := g.series[contenidoID]
		if !ok || !s.Disponible {
			return nil, errors.New("serie no disponible")
		}
		item = *s
	default:
		return nil, errors.New("tipo inválido: use 'pelicula' o 'serie'")
	}

	reg := RegistroReproduccion{
		ID:           len(g.reproducciones) + 1,
		UsuarioID:    usuarioID,
		Tipo:         tipoNorm,
		ContenidoID:  contenidoID,
		CostoCalculo: item.CalcularCostoAlquiler(),
		Estado:       "Reproduciendo",
	}
	g.reproducciones = append(g.reproducciones, reg)
	g.eventosCanal <- fmt.Sprintf("Reproducción -> %s por usuario #%d", item.ObtenerDetalle(), usuarioID)
	return &reg, nil
}

// ListarReproducciones devuelve las reproducciones registradas.
func (g *GestorStreaming) ListarReproducciones() []RegistroReproduccion {
	g.mu.Lock()
	defer g.mu.Unlock()
	res := make([]RegistroReproduccion, len(g.reproducciones))
	copy(res, g.reproducciones)
	return res
}
