package streaming

// Reproducible define el contrato que deben cumplir los contenidos de la plataforma.
// En Go la implementación es implícita: cualquier struct que tenga estos métodos satisface la interfaz.
type Reproducible interface {
	ObtenerDetalle() string
	CalcularCostoAlquiler() float64
}
