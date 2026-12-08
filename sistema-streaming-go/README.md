# Sistema de Gestión de Streaming - Avance de Desarrollo (Autónomo 2)

## 1. Descripción del Avance
En esta etapa se implementa el núcleo lógico del sistema en lenguaje **Go**, trasladando la planificación modular del Autónomo 1 hacia estructuras de datos y programación orientada a objetos mediante `struct`, paquetes encapsulados, manejo de errores e interfaces.

## 2. Estructura de Clases (Structs) y Paquetes
* **Paquete `streaming` (`modelos.go`):**
  * **`Pelicula`:** Modela las películas del catálogo. Sus campos (`id`, `titulo`, `genero`, `precioBase`, `disponible`) están encapsulados (inicial en minúscula) para evitar modificaciones no autorizadas desde el paquete `main`.
  * **`Serie`:** Modela series por temporadas con atributos privados (`id`, `titulo`, `temporadas`, `costoTemp`).
  * **Constructores (`NuevaPelicula`, `NuevaSerie`):** Centralizan la creación de objetos validando reglas de negocio (IDs positivos, títulos no vacíos, precios válidos) y retornando errores explícitos mediante el paquete `errors`.
  * **Métodos Setters (`ActualizarPrecio`):** Permiten modificar el estado interno de los objetos de forma controlada previa validación.
* **Paquete `streaming` (`interfaces.go`):**
  * **Interfaz `Reproducible`:** Define los métodos `ObtenerDetalle()` y `CalcularCostoAlquiler()`. Tanto `Pelicula` como `Serie` implementan esta interfaz de forma implícita.
* **Paquete `main` (`main.go`):**
  * Gestiona un `slice` de tipo `[]streaming.Reproducible` para almacenar dinámicamente los contenidos y demostrar polimorfismo en la función `MostrarCatalogo`.

## 3. Funcionalidades Pendientes (Para Entrega Final)
* Conexión de los servicios mediante endpoints HTTP / JSON (Unidad 4).
* Módulo de gestión de suscripciones de usuarios y registro de historial de reproducción.