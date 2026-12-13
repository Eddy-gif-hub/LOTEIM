package servicios_web

import (
	"encoding/json"
	"fmt"
	"loteim/clientes"
	"loteim/gestion_clientes"
	"loteim/gestion_materiales"
	"loteim/materiales"
	"loteim/modelos"
	"loteim/pedidos"
	"loteim/productos"
	"loteim/ventas"
	"net/http"
)

// RegistrarRutas configura las rutas del servidor web.
// REcibe el catalogo original y lo utiliza para responder las consultas HTTP.
func RegistrarRutas(
	catalogo *[]*modelos.Producto,
	catalogoClientes *[]*clientes.Cliente,
	catalogoMateriales *[]*materiales.Material,
	catalogoPedidos *[]*pedidos.Pedido,
	catalogoVentas *[]*ventas.Venta,
) {
	// Ruta para consultar los productos mediante GET.
	http.HandleFunc("/api/productos", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
			return
		}

		// Indicamos que la respuesta sera JSON.
		w.Header().Set("Content-Type", "application/json")

		// Convertimos el catalogo en una lista de respuestas.
		resultado := ConvertirProductos(*catalogo)

		// Enviamos los productos en formato JSON.
		json.NewEncoder(w).Encode(resultado)
	})

	// Ruta para consultar los clientes mediante GET.
	http.HandleFunc("/api/clientes", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
			return
		}

		// Indicamos que la respuesta sera JSON.
		w.Header().Set("Content-Type", "application/json")

		// Convertimos el catalogo de clientes a JSON.
		resultado := ConvertirClientes(*catalogoClientes)

		// Enviamos los clientes.
		json.NewEncoder(w).Encode(resultado)
	})

	// Ruta para consultar los materiales mediante GET.
	http.HandleFunc("/api/materiales", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
			return
		}

		// Indicamos que la respuesta sera JSON.
		w.Header().Set("Content-Type", "application/json")

		// Convertimos el inventario a JSON.
		resultado := ConvertirMateriales(*catalogoMateriales)

		// Enviamos los materiales.
		json.NewEncoder(w).Encode(resultado)
	})

	// Ruta para registrar clientes mediante POST.
	http.HandleFunc("/api/clientes/registrar", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
			return
		}

		ManejadorRegistrarCliente(w, r, catalogoClientes)
	})
	// Ruta para registrar productos mediante POST.
	http.HandleFunc("/api/productos/registrar", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
			return
		}

		ManejadorRegistrarProducto(w, r, catalogo)
	})

	// Ruta para registrar materiales mediante POST.
	http.HandleFunc("/api/materiales/registrar", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
			return
		}

		ManejadorRegistrarMaterial(w, r, catalogoMateriales)
	})

	// Ruta para consultar los pedidos mediante GET.
	http.HandleFunc("/api/pedidos", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		resultado := ConvertirPedidos(*catalogoPedidos)

		json.NewEncoder(w).Encode(resultado)
	})

	// Ruta para consultar las ventas mediante GET.
	http.HandleFunc("/api/ventas", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		resultado := ConvertirVentas(*catalogoVentas)

		json.NewEncoder(w).Encode(resultado)
	})

}

// IniciarServidor pone en funcionamiento el servidor web.

func IniciarServidor(
	catalogo []*modelos.Producto,
	catalogoClientes *[]*clientes.Cliente,
	catalogoMateriales *[]*materiales.Material,
	catalogoPedidos *[]*pedidos.Pedido,
	catalogoVentas *[]*ventas.Venta,
) { // Aqui recibde una lista de punteros .

	RegistrarRutas(&catalogo, catalogoClientes, catalogoMateriales, catalogoPedidos, catalogoVentas) // Prepara y deja anotadas todas las rutas disponibles en el servidor antes de empezar a escuchar conexiones.

	fmt.Println("Servidor LOTEIM iniciado en http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)

	if err != nil {
		fmt.Println("Error al iniciar el servidor:", err)
	}
}

// ProductoRespuesta define los datos que enviaremos en formato JSON.
type ProductoRespuesta struct {
	Codigo    string  `json:"codigo"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
}

// ProductoJSON recibe los datos enviados por el cliente.
type ProductoJSON struct {
	Codigo    string  `json:"codigo"`
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
}

// ClienteRespuesta define los datos que enviaremos en formato JSON.
type ClienteRespuesta struct {
	Identificacion string `json:"identificacion"`
	Nombre         string `json:"nombre"`
	Correo         string `json:"correo"`
	Telefono       string `json:"telefono"`
}

// ClienteJSON recibe los datos enviados por el cliente.
type ClienteJSON struct {
	Identificacion string `json:"identificacion"`
	Nombre         string `json:"nombre"`
	Correo         string `json:"correo"`
	Telefono       string `json:"telefono"`
}

// MaterialRespuesta define los datos que enviaremos en formato JSON.
type MaterialRespuesta struct {
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Unidad   string  `json:"unidad"`
	Cantidad float64 `json:"cantidad"`
}

// MaterialJSON recibe los datos enviados por el cliente.
type MaterialJSON struct {
	Codigo   string  `json:"codigo"`
	Nombre   string  `json:"nombre"`
	Unidad   string  `json:"unidad"`
	Cantidad float64 `json:"cantidad"`
}

// PedidoRespuesta define los datos que enviaremos en formato JSON.
type PedidoRespuesta struct {
	Codigo  string  `json:"codigo"`
	Cliente string  `json:"cliente"`
	Total   float64 `json:"total"`
	Estado  string  `json:"estado"`
}

// VentaRespuesta define los datos que enviaremos en formato JSON.
type VentaRespuesta struct {
	Codigo       string  `json:"codigo"`
	CodigoPedido string  `json:"codigoPedido"`
	Total        float64 `json:"total"`
	Estado       string  `json:"estado"`
}

// ConvertirProductos transforma el catalogo en una lista de respuestas JSON.
func ConvertirProductos(catalogo []*modelos.Producto) []ProductoRespuesta {

	// Creamos una lista vacia para las respuestas.
	resultado := make([]ProductoRespuesta, 0)

	// Recorremos los productos del catalogo.
	for _, producto := range catalogo {

		// Evitamos procesar productos nulos.
		if producto == nil {
			continue
		}

		// Creamos la respuesta utilizando los getters.
		respuesta := ProductoRespuesta{
			Codigo:    producto.GetCodigo(),
			Nombre:    producto.GetNombre(),
			Categoria: producto.GetCategoria(),
			Precio:    producto.GetPrecio(),
		}

		// Agregamos el producto convertido a la lista.
		resultado = append(resultado, respuesta)
	}

	return resultado
}

// ManejadorRegistrarProducto recibe productos mediante JSON.
func ManejadorRegistrarProducto(w http.ResponseWriter, r *http.Request, catalogo *[]*modelos.Producto) {

	// Indicamos que la respuesta sera JSON.
	w.Header().Set("Content-Type", "application/json")

	// Creamos una variable para recibir los datos JSON.
	var datos ProductoJSON

	// Convertimos el JSON recibido en una estructura de Go.
	err := json.NewDecoder(r.Body).Decode(&datos) //DESERIALIZACION

	if err != nil {
		http.Error(w, "Error al leer los datos JSON", http.StatusBadRequest)
		return
	}
	// Creamos el producto utilizando el constructor original.
	nuevo := modelos.NuevoProducto(
		datos.Codigo,
		datos.Nombre,
		datos.Categoria,
	)

	// Establecemos el precio del producto.
	err = nuevo.SetPrecio(datos.Precio)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Registramos el producto en el catalogo original.
	listaActualizada, err := productos.RegistrarProducto(*catalogo, nuevo)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Actualizamos el catalogo con la lista devuelta.
	*catalogo = listaActualizada
	// Indicamos que el producto fue registrado correctamente.
	w.WriteHeader(http.StatusCreated)

	// Enviamos la respuesta en formato JSON.
	respuesta := map[string]string{
		"mensaje": "Producto registrado correctamente",
		"codigo":  nuevo.GetCodigo(),
	}

	json.NewEncoder(w).Encode(respuesta)
}

// ManejadorRegistrarCliente recibe clientes mediante JSON.
func ManejadorRegistrarCliente(w http.ResponseWriter, r *http.Request, catalogo *[]*clientes.Cliente) {

	// Indicamos que la respuesta sera JSON.
	w.Header().Set("Content-Type", "application/json")

	// Creamos una variable para recibir los datos JSON.
	var datos ClienteJSON

	// Convertimos el JSON recibido en una estructura de Go.
	err := json.NewDecoder(r.Body).Decode(&datos)

	if err != nil {
		http.Error(w, "Error al leer los datos JSON", http.StatusBadRequest)
		return
	}

	// Creamos el cliente utilizando el constructor original.
	nuevo, err := clientes.NuevoCliente(
		datos.Identificacion,
		datos.Nombre,
		datos.Correo,
		datos.Telefono,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Registramos el cliente en el catalogo original.
	listaActualizada, err := gestion_clientes.RegistrarCliente(*catalogo, nuevo)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Actualizamos el catalogo de clientes.
	*catalogo = listaActualizada

	// Indicamos que el cliente fue registrado correctamente.
	w.WriteHeader(http.StatusCreated)

	// Enviamos la respuesta en formato JSON.
	respuesta := map[string]string{
		"mensaje":        "Cliente registrado correctamente",
		"identificacion": nuevo.GetIdentificacion(),
	}

	json.NewEncoder(w).Encode(respuesta)
}

// ConvertirClientes transforma el catalogo de clientes en respuestas JSON.
func ConvertirClientes(catalogo []*clientes.Cliente) []ClienteRespuesta {

	// Creamos una lista vacia para las respuestas.
	resultado := make([]ClienteRespuesta, 0)

	// Recorremos los clientes registrados.
	for _, cliente := range catalogo {

		// Evitamos procesar clientes nulos.
		if cliente == nil {
			continue
		}

		// Obtenemos los datos utilizando los getters.
		respuesta := ClienteRespuesta{
			Identificacion: cliente.GetIdentificacion(),
			Nombre:         cliente.GetNombre(),
			Correo:         cliente.GetCorreo(),
			Telefono:       cliente.GetTelefono(),
		}

		// Agregamos el cliente convertido a la lista.
		resultado = append(resultado, respuesta)
	}
	return resultado
}

// ConvertirMateriales transforma el inventario en respuestas JSON.
func ConvertirMateriales(catalogo []*materiales.Material) []MaterialRespuesta {

	resultado := make([]MaterialRespuesta, 0)

	for _, material := range catalogo {

		if material == nil {
			continue
		}

		respuesta := MaterialRespuesta{
			Codigo:   material.GetCodigo(),
			Nombre:   material.GetNombre(),
			Unidad:   material.GetUnidad(),
			Cantidad: material.GetCantidad(),
		}

		resultado = append(resultado, respuesta)
	}

	return resultado
}

// ManejadorRegistrarMaterial recibe materiales mediante JSON.
func ManejadorRegistrarMaterial(w http.ResponseWriter, r *http.Request, catalogo *[]*materiales.Material) {

	// Indicamos que la respuesta sera JSON.
	w.Header().Set("Content-Type", "application/json")

	// Creamos una variable para recibir los datos JSON.
	var datos MaterialJSON

	// Convertimos el JSON recibido en una estructura de Go.
	err := json.NewDecoder(r.Body).Decode(&datos)

	if err != nil {
		http.Error(w, "Error al leer los datos JSON", http.StatusBadRequest)
		return
	}

	// Creamos el material utilizando el constructor original.
	nuevo, err := materiales.NuevoMaterial(
		datos.Codigo,
		datos.Nombre,
		datos.Unidad,
		datos.Cantidad,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Registramos el material en el inventario original.
	listaActualizada, err := gestion_materiales.RegistrarMaterial(*catalogo, nuevo)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Actualizamos el catalogo de materiales.
	*catalogo = listaActualizada

	// Indicamos que el material fue registrado correctamente.
	w.WriteHeader(http.StatusCreated)

	// Enviamos la respuesta en formato JSON.
	respuesta := map[string]string{
		"mensaje": "Material registrado correctamente",
		"codigo":  nuevo.GetCodigo(),
	}

	json.NewEncoder(w).Encode(respuesta)
}

// ConvertirPedidos transforma el catalogo de pedidos en respuestas JSON.
func ConvertirPedidos(catalogo []*pedidos.Pedido) []PedidoRespuesta {

	// Creamos una lista vacia para las respuestas.
	resultado := make([]PedidoRespuesta, 0)

	// Recorremos los pedidos registrados.
	for _, pedido := range catalogo {

		// Evitamos procesar pedidos nulos.
		if pedido == nil {
			continue
		}

		// Obtenemos el nombre del cliente.
		nombreCliente := "No disponible"

		if pedido.GetCliente() != nil {
			nombreCliente = pedido.GetCliente().GetNombre()
		}

		// Creamos la respuesta utilizando los getters.
		respuesta := PedidoRespuesta{
			Codigo:  pedido.GetCodigo(),
			Cliente: nombreCliente,
			Total:   pedido.GetTotal(),
			Estado:  pedido.GetEstado(),
		}

		// Agregamos el pedido convertido a la lista.
		resultado = append(resultado, respuesta)
	}

	return resultado
}

// ConvertirVentas transforma el catalogo de ventas en respuestas JSON.
func ConvertirVentas(catalogo []*ventas.Venta) []VentaRespuesta {

	resultado := make([]VentaRespuesta, 0)

	for _, venta := range catalogo {

		if venta == nil {
			continue
		}

		codigoPedido := ""

		if venta.GetPedido() != nil {
			codigoPedido = venta.GetPedido().GetCodigo()
		}

		respuesta := VentaRespuesta{
			Codigo:       venta.GetCodigo(),
			CodigoPedido: codigoPedido,
			Total:        venta.GetTotal(),
			Estado:       venta.GetEstado(),
		}

		resultado = append(resultado, respuesta)
	}

	return resultado
}
