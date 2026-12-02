package gestion_materiales

import (
	"errors"
	"fmt"
	"loteim/materiales"
)

// RegistrarMaterial agrega un material al inventario.
// Verifica que no exista otro material con el mismo código.
func RegistrarMaterial(lista []*materiales.Material, nuevo *materiales.Material) ([]*materiales.Material, error) {

	// Recorre los materiales registrados.
	for _, material := range lista {

		// Comprueba si el código ya existe.
		if material.GetCodigo() == nuevo.GetCodigo() {
			return lista, errors.New("el codigo del material ya existe")
		}
	}

	// Agrega el nuevo material al inventario.
	lista = append(lista, nuevo)

	return lista, nil
}

// MostrarMateriales muestra todos los materiales del inventario.
func MostrarMateriales(lista []*materiales.Material) {

	// Comprueba si el inventario está vacío.
	if len(lista) == 0 {
		fmt.Println("No hay materiales registrados.")
		return
	}

	fmt.Println("\n--- INVENTARIO DE MATERIALES ---")

	// Recorre y muestra cada material registrado.
	for _, material := range lista {
		fmt.Println("Codigo:", material.GetCodigo())
		fmt.Println("Nombre:", material.GetNombre())
		fmt.Println("Unidad:", material.GetUnidad())
		fmt.Println("Cantidad disponible:", material.GetCantidad())
		fmt.Println("--------------------------------")
	}
}

// BuscarMaterial busca un material mediante su código.
func BuscarMaterial(lista []*materiales.Material, codigo string) (*materiales.Material, error) {

	// Recorre los materiales registrados.
	for _, material := range lista {

		// Compara el código solicitado con el código registrado.
		if material.GetCodigo() == codigo {
			return material, nil
		}
	}

	// Devuelve un error si no encuentra el material.
	return nil, errors.New("material no encontrado")
}

// ActualizarCantidad modifica las existencias de un material.
func ActualizarCantidad(lista []*materiales.Material, codigo string, nuevaCantidad float64) error {

	// Busca el material mediante su código.
	material, err := BuscarMaterial(lista, codigo)
	if err != nil {
		return err
	}

	// Actualiza la cantidad utilizando el setter.
	err = material.SetCantidad(nuevaCantidad)
	if err != nil {
		return err
	}

	return nil
}

// EliminarMaterial retira un material del inventario.
func EliminarMaterial(lista []*materiales.Material, codigo string) ([]*materiales.Material, error) {

	// Creamos una nueva lista para conservar los materiales.
	var nuevaLista []*materiales.Material

	// Variable que indica si encontramos el material.
	encontrado := false

	// Recorremos todos los materiales registrados.
	for _, material := range lista {

		// Comprobamos si el código coincide.
		if material.GetCodigo() == codigo {
			encontrado = true
		} else {
			// Conservamos los materiales que no se eliminan.
			nuevaLista = append(nuevaLista, material)
		}
	}

	// Verificamos si encontramos el material.
	if !encontrado {
		return lista, errors.New("material no encontrado")
	}

	return nuevaLista, nil
}
