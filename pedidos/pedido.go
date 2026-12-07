package pedidos

import (
	"errors"
	"fmt"
	"loteim/carrito"
	"loteim/clientes"
)

// Pedido representa una solicitud de compra realizada por un cliente.
type Pedido struct {
	codigo  string
	cliente *clientes.Cliente
	carrito *carrito.Carrito
	total   float64
	estado  string
}

// NuevoPedido crea un pedido con los datos iniciales.
func NuevoPedido(codigo string, cliente *clientes.Cliente, carrito *carrito.Carrito) (*Pedido, error) {
	if codigo == "" {
		return nil, errors.New("el codigo del pedido no puede estar vacio")
	}

	if cliente == nil {
		return nil, errors.New("el cliente no puede estar vacio")
	}

	if carrito == nil {
		return nil, errors.New("el carrito no puede estar vacio")
	}

	return &Pedido{
		codigo:  codigo,
		cliente: cliente,
		carrito: carrito,
		total:   0,
		estado:  "Pendiente",
	}, nil
}

// GetCodigo permite consultar el codigo del pedido.
func (p *Pedido) GetCodigo() string {
	return p.codigo
}

// GetCliente permite consultar el cliente del pedido.
func (p *Pedido) GetCliente() *clientes.Cliente {
	return p.cliente
}

// GetCarrito permite consultar el carrito del pedido.
func (p *Pedido) GetCarrito() *carrito.Carrito {
	return p.carrito
}

// GetTotal permite consultar el total del pedido.
func (p *Pedido) GetTotal() float64 {
	return p.total
}

// GetEstado permite consultar el estado actual del pedido.
func (p *Pedido) GetEstado() string {
	return p.estado
}

// SetEstado permite actualizar el estado del pedido.
func (p *Pedido) SetEstado(estado string) error {
	if estado == "" {
		return errors.New("el estado no puede estar vacio")
	}

	p.estado = estado
	return nil
}

// SetTotal permite actualizar el total del pedido.
func (p *Pedido) SetTotal(total float64) error {
	if total < 0 {
		return errors.New("el total no puede ser negativo")
	}

	p.total = total
	return nil
}

// CalcularTotalPedido obtiene el total de los productos del carrito.
func (p *Pedido) CalcularTotalPedido() error {
	if p == nil {
		return errors.New("el pedido no puede estar vacio")
	}

	if p.carrito == nil {
		return errors.New("el carrito no puede estar vacio")
	}

	total := p.carrito.CalcularTotal()

	return p.SetTotal(total)
}

// PedidoOperaciones define las operaciones de un pedido.
type PedidoOperaciones interface {
	GetCodigo() string
	GetTotal() float64
	GetEstado() string
	CalcularTotalPedido() error
}

// Verifica que Pedido implemente la interfaz PedidoOperaciones.
var _ PedidoOperaciones = (*Pedido)(nil)

// MostrarResumenPedido muestra la información principal de un pedido.
func MostrarResumenPedido(p PedidoOperaciones) {
	fmt.Println("Codigo del pedido:", p.GetCodigo())
	fmt.Println("Total del pedido:", p.GetTotal())
	fmt.Println("Estado del pedido:", p.GetEstado())
}

// RegistrarPedido agrega un nuevo pedido a la lista.
func RegistrarPedido(lista []*Pedido, nuevo *Pedido) ([]*Pedido, error) {

	if nuevo == nil {
		return lista, errors.New("el pedido no puede estar vacio")
	}

	for _, pedido := range lista {
		if pedido == nil {
			continue
		}

		if pedido.GetCodigo() == nuevo.GetCodigo() {
			return lista, errors.New("ya existe un pedido con ese codigo")
		}
	}

	lista = append(lista, nuevo)

	return lista, nil
}

// MostrarPedidos muestra todos los pedidos registrados.

func MostrarPedidos(lista []*Pedido) {

	if len(lista) == 0 {
		fmt.Println("No existen pedidos registrados.")
		return
	}

	for _, pedido := range lista {

		if pedido == nil {
			continue
		}

		fmt.Println("\n--- INFORMACION DEL PEDIDO ---")
		fmt.Println("Codigo:", pedido.GetCodigo())

		if pedido.GetCliente() != nil {
			fmt.Println("Cliente:", pedido.GetCliente().GetNombre())
		} else {
			fmt.Println("Cliente: No disponible")
		}

		fmt.Println("Total:", pedido.GetTotal())
		fmt.Println("Estado:", pedido.GetEstado())
	}
}

// BuscarPedido busca un pedido utilizando su codigo.
func BuscarPedido(lista []*Pedido, codigo string) (*Pedido, error) {

	for _, pedido := range lista {

		if pedido == nil {
			continue
		}

		if pedido.GetCodigo() == codigo {
			return pedido, nil
		}
	}

	return nil, errors.New("pedido no encontrado")
}

// ActualizarEstadoPedido modifica el estado de un pedido.
func ActualizarEstadoPedido(lista []*Pedido, codigo string, nuevoEstado string) error {

	// Buscamos el pedido por su codigo.
	pedido, err := BuscarPedido(lista, codigo)

	if err != nil {
		return err
	}

	// Actualizamos el estado del pedido.
	return pedido.SetEstado(nuevoEstado)
}

// EliminarPedido elimina un pedido utilizando su codigo.
func EliminarPedido(lista []*Pedido, codigo string) ([]*Pedido, error) {

	// Creamos una nueva lista de pedidos.
	nuevaLista := []*Pedido{}

	// Comprobamos si encontramos el pedido.
	encontrado := false

	// Recorremos todos los pedidos.
	for _, pedido := range lista {

		if pedido.GetCodigo() == codigo {
			encontrado = true
		} else {
			nuevaLista = append(nuevaLista, pedido)
		}
	}

	// Comprobamos si el pedido existia.
	if !encontrado {
		return lista, errors.New("pedido no encontrado")
	}

	return nuevaLista, nil
}
