package streaming

// Reproducible define el contrato común para contenidos reproducibles en streaming.
type Reproducible interface {
	ObtenerDetalle() string
	CalcularCostoAlquiler() float64
}
