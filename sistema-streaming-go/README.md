Markdown
# Sistema de Gestión de Streaming (Proyecto Final - POO en Go)

**Integrantes:**
* Jhair Guanipatin

**Fecha:** 13 de diciembre de 2026

## Objetivo del Programa
Integrar los conocimientos de las cuatro unidades de Programación Orientada a Objetos en Go mediante un sistema de gestión de plataforma de streaming que administra películas, series, usuarios y reproducciones, incorporando concurrencia (*goroutines*, canales y `sync.Mutex`) y ocho servicios web con serialización **JSON**.

## Principales Funcionalidades
* **Modelado y Encapsulación (`streaming/modelos.go`):** Estructuras `Pelicula`, `Serie`, `Usuario` y `RegistroReproduccion` con validaciones, constructores y etiquetas JSON.
* **Interfaces (`streaming/interfaces.go`):** Contrato `Reproducible` implementado por películas y series para obtener detalles y calcular costos de alquiler.
* **Concurrencia (`streaming/servicio.go`):** Procesamiento concurrente de eventos mediante canales, *goroutines*, `sync.WaitGroup` y sincronización segura con `sync.Mutex`.
* **Servicios Web y Serialización JSON (`main.go`):** Servidor HTTP en `http://localhost:8080` con 8 servicios web para consultar, crear, actualizar, eliminar y reproducir contenido devolviendo respuestas en formato JSON.

## Cómo Ejecutar el Proyecto
1. Abre la terminal en la carpeta raíz del proyecto (`sistema-streaming`).
2. Verifica que `go.mod` tenga `go 1.27` y ejecuta:
   ```bash
   go run main.go
