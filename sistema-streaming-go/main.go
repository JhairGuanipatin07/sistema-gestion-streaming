package main

import (
	"fmt"
	"sistema-streaming/streaming"
)

// MostrarCatalogo utiliza polimorfismo: recibe un slice de la interfaz Reproducible
// y procesa tanto películas como series de manera uniforme.
func MostrarCatalogo(items []streaming.Reproducible) {
	fmt.Println("\n--- CATÁLOGO DE CONTENIDO DISPONIBLE ---")
	for i, item := range items {
		fmt.Printf("%d. %s | Costo final: $%.2f\n", i+1, item.ObtenerDetalle(), item.CalcularCostoAlquiler())
	}
}

func main() {
	fmt.Println("=== SISTEMA DE GESTIÓN DE STREAMING (AVANCE AUTÓNOMO 2) ===")

	// Slice de la interfaz para almacenar distintos tipos de contenido (Estructura de datos)
	var catalogo []streaming.Reproducible

	// 1. Creación de instancias usando constructores y manejo de errores
	peli1, err := streaming.NuevaPelicula(101, "Interestelar", "Ciencia Ficción", 4.50)
	if err != nil {
		fmt.Println("No se pudo registrar:", err)
	} else {
		catalogo = append(catalogo, peli1)
	}

	serie1, err := streaming.NuevaSerie(201, "Dark", 3, 2.00)
	if err != nil {
		fmt.Println("No se pudo registrar:", err)
	} else {
		catalogo = append(catalogo, serie1)
	}

	// 2. Prueba intencional de manejo de errores (título vacío)
	_, errInvalido := streaming.NuevaPelicula(102, "", "Acción", 3.00)
	if errInvalido != nil {
		fmt.Println("\n[Prueba de validación]:", errInvalido)
	}

	// 3. Prueba de encapsulación y método setter seguro
	fmt.Println("\nActualizando precio de película...")
	if err := peli1.ActualizarPrecio(5.00); err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Precio actualizado correctamente.")
	}

	// 4. Ejecución polimórfica recorriendo el slice de interfaces
	MostrarCatalogo(catalogo)
}
