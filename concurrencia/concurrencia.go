package concurrencia

import (
	"fmt"
	"sync"
)

// ConsultarCatalogo simula la consulta concurrente de productos.
func ConsultarCatalogo() {

	fmt.Println("Consultando catalogo de productos...")
}

// EjecutarConsulta inicia y espera la tarea concurrente.
func EjecutarConsulta() {

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		ConsultarCatalogo()
	}()
	wg.Wait()
}

// EnviarResultado comunica el resultado de una consulta.
func EnviarResultado() {

	// Creamos un canal que transporta textos.
	canal := make(chan string)

	// Ejecutamos una goroutine.
	go func() {
		canal <- "Catalogo consultado correctamente"
	}()

	// Recibimos el resultado.
	resultado := <-canal

	fmt.Println(resultado)
}
