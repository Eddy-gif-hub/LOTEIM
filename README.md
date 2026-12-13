# LOTEIM — Sistema de Gestión de E-commerce

## 1. Descripción del proyecto

LOTEIM es un sistema de gestión de comercio electrónico desarrollado en Go (Golang), orientado a administrar la comercialización de cortinas, pérgolas y toldos.

El sistema permite gestionar productos, clientes, inventario de materiales, carritos de compra, pedidos y ventas. Además, incorpora servicios web que permiten consultar y registrar información mediante solicitudes HTTP y datos en formato JSON.

## 2. Objetivo

Desarrollar un sistema de gestión de comercio electrónico utilizando Go (Golang), aplicando los conocimientos adquiridos durante las unidades académicas 1, 2, 3 y 4, incluyendo programación funcional, estructuras, métodos, interfaces, manejo de errores, concurrencia y servicios web.

## 3. Información del proyecto

- **Nombre:** LOTEIM.
- **Tipo:** Proyecto académico individual.
- **Institución:** Universidad Internacional del Ecuador (UIDE).
- **Carrera:** Ingeniería en Sistemas.
- **Lenguaje:** Go (Golang).
- **Entorno de desarrollo:** Visual Studio Code.
- **Fecha de entrega:** 13 de diciembre de 2026.

## 4. Productos comercializados

- Cortinas zebra.
- Cortinas tradicionales.
- Cortinas paneladas.
- Cortinas enrollables.
- Cortinas romanas.
- Cortinas para claraboyas.
- Pérgolas.
- Toldos.

## 5. Tecnologías utilizadas

- Go (Golang): desarrollo de la lógica del sistema.
- Visual Studio Code: entorno de programación.
- Git: control de versiones.
- GitHub: alojamiento del repositorio.
- HTTP: comunicación mediante servicios web.
- JSON: intercambio y representación de datos.

## 6. Paradigma de programación

El sistema aplica principios de programación funcional en las operaciones correspondientes, mediante funciones reutilizables, cálculos independientes, parámetros, valores de retorno y separación de responsabilidades.

También incorpora estructuras, métodos, encapsulación, interfaces y polimorfismo, utilizando los mecanismos propios del lenguaje Go.

## 7. Módulos del sistema

El proyecto se encuentra organizado en los siguientes módulos:

1. Gestión de productos.
2. Gestión de clientes.
3. Gestión de inventario de materiales.
4. Carrito de compras.
5. Gestión de pedidos.
6. Gestión de ventas.
7. Concurrencia.
8. Servicios web.

### 7.1. Gestión de productos

Permite registrar, mostrar, buscar, actualizar y eliminar productos. También controla códigos duplicados y valida los precios.

### 7.2. Gestión de clientes

Permite registrar clientes, consultar información, buscar por identificación, actualizar datos y eliminar registros.

### 7.3. Gestión de inventario de materiales

Administra los materiales utilizados en la fabricación de productos, como telas, tubos de aluminio, cadenas, mecanismos, soportes, perfiles y lonas.

Permite registrar materiales, consultar existencias, actualizar cantidades y eliminar registros.

### 7.4. Carrito de compras

Permite agregar productos, consultar su contenido, actualizar cantidades, calcular subtotales y obtener el total de compra.

### 7.5. Gestión de pedidos

Permite crear pedidos asociados a clientes y carritos de compra, calcular el total, consultar información, actualizar estados y eliminar registros.

### 7.6. Gestión de ventas

Permite crear ventas a partir de pedidos, registrar operaciones, consultar información, actualizar estados y eliminar registros.

### 7.7. Concurrencia

Se implementan mecanismos de concurrencia mediante:

- Goroutines: ejecución de tareas concurrentes.
- WaitGroup: sincronización y espera de tareas.
- Channels: comunicación entre goroutines.

### 7.8. Servicios web

El proyecto incorpora un servidor HTTP en Go que permite consultar y registrar información mediante solicitudes GET y POST.

Los datos se reciben y responden utilizando JSON.

## 8. Estructura del proyecto

El proyecto utiliza una organización modular mediante paquetes de Go.

- **carrito/**: operaciones del carrito de compras.
- **clientes/**: estructura y datos de los clientes.
- **concurrencia/**: implementación de goroutines y channels.
- **gestion_clientes/**: administración de clientes.
- **gestion_materiales/**: administración del inventario.
- **materiales/**: estructura de los materiales.
- **modelos/**: estructura principal de productos.
- **productos/**: operaciones del catálogo de productos.
- **pedidos/**: gestión de pedidos.
- **ventas/**: gestión de ventas.
- **servicios_web/**: servidor HTTP, rutas y operaciones JSON.
- **main.go**: punto de entrada y ejecución del sistema.
- **go.mod**: configuración del módulo de Go.
- **README.md**: documentación general del proyecto.

## 9. Conceptos de programación aplicados

### Unidad 1 y Unidad 2

- Variables y tipos de datos.
- Condicionales.
- Estructuras iterativas.
- Funciones.
- Paquetes e importaciones.
- Arrays, slices y maps.

### Unidad 3: encapsulación, interfaces y manejo de errores

**Encapsulación**
- Protección de atributos mediante campos no exportados.
- Métodos getters y setters.
- Validación de información.

**Manejo de errores**
- Creación y devolución de errores.
- Validación de precios y cantidades.
- Control de códigos duplicados.
- Comprobación de resultados de las operaciones.

**Interfaces y polimorfismo**
- Definición de interfaces.
- Implementación de interfaces en estructuras.
- Aplicación del polimorfismo.

### Unidad 4: concurrencia y servicios web

**Concurrencia**
- Implementación de goroutines.
- Sincronización mediante WaitGroup.
- Comunicación mediante channels.

**Servicios web**
- Creación de un servidor HTTP.
- Configuración de rutas.
- Manejo de solicitudes GET y POST.
- Serialización de datos a JSON.
- Deserialización de JSON a estructuras de Go.
- Validación de datos recibidos.

## 10. Servicios web implementados

LOTEIM dispone de ocho endpoints HTTP implementados y probados.

| N.º | Método | Endpoint | Funcionalidad |
|---|---|---|---|
| 1 | GET | `/api/productos` | Consultar productos. |
| 2 | POST | `/api/productos/registrar` | Registrar productos. |
| 3 | GET | `/api/clientes` | Consultar clientes. |
| 4 | POST | `/api/clientes/registrar` | Registrar clientes. |
| 5 | GET | `/api/materiales` | Consultar materiales. |
| 6 | POST | `/api/materiales/registrar` | Registrar materiales. |
| 7 | GET | `/api/pedidos` | Consultar pedidos. |
| 8 | GET | `/api/ventas` | Consultar ventas. |

### Ejemplos de solicitudes POST

**Registrar un producto**

```json
{
  "codigo": "P003",
  "nombre": "Cortina Romana",
  "categoria": "Cortinas",
  "precio": 75
}
```

**Registrar un cliente**

```json
{
  "identificacion": "1712345678",
  "nombre": "Maria Fernanda Lopez",
  "correo": "maria@gmail.com",
  "telefono": "0991234567"
}
```

**Registrar un material**

```json
{
  "codigo": "MAT002",
  "nombre": "Tubo de aluminio",
  "unidad": "unidades",
  "cantidad": 15
}
```

### Dirección del servidor

El servidor se ejecuta localmente en:

`http://localhost:8080`

Las rutas GET pueden consultarse desde el navegador o mediante herramientas de solicitudes HTTP. Las rutas POST reciben datos JSON.

## 11. Validaciones y pruebas

Durante el desarrollo se realizaron pruebas para comprobar el funcionamiento de los módulos y servicios web.

Entre las validaciones realizadas se encuentran:

- Registro y consulta de productos.
- Validación de códigos duplicados.
- Registro y consulta de clientes.
- Validación de identificaciones duplicadas.
- Actualización de datos.
- Rechazo de cantidades negativas.
- Registro y consulta de materiales.
- Incorporación y actualización de productos en el carrito.
- Cálculo de totales de compra.
- Creación y consulta de pedidos.
- Registro y consulta de ventas.
- Pruebas de endpoints mediante navegador y PowerShell.
- Comprobación de respuestas JSON.
- Ejecución de tareas concurrentes.

## 12. Almacenamiento de información

En la etapa actual, el sistema administra la información en memoria mediante estructuras y slices de Go.

No se utiliza todavía una base de datos externa. Por este motivo, los datos de prueba se restablecen cuando el programa se vuelve a ejecutar.

## 13. Instalación y ejecución

### Requisitos

- Go instalado.
- Visual Studio Code.
- Extensión de Go para Visual Studio Code (recomendada).
- Git (para gestionar el repositorio).

### Compilación

Desde la carpeta raíz del proyecto ejecutar:

```powershell
go build ./...
```

### Ejecución

```powershell
go run .
```

### Acceso a los servicios web

Con el servidor activo, se pueden consultar los endpoints desde:

`http://localhost:8080`

Para detener el servidor se utiliza `Ctrl + C` en la terminal donde se está ejecutando.

## 14. Control de versiones

El proyecto utiliza Git para gestionar el historial de cambios y GitHub para alojar el código fuente.

Repositorio:

https://github.com/Eddy-gif-hub/LOTEIM

## 15. Estado actual del proyecto

**Funcionalidades implementadas:**

- Gestión de productos.
- Gestión de clientes.
- Gestión de materiales.
- Carrito de compras.
- Gestión de pedidos.
- Gestión de ventas.
- Validaciones y manejo de errores.
- Encapsulación, interfaces y polimorfismo.
- Concurrencia mediante goroutines y channels.
- Servidor HTTP.
- Ocho servicios web.
- Serialización y deserialización JSON.

**Aspectos previstos para futuras mejoras:**

- Incorporación de una base de datos.
- Desarrollo de una interfaz gráfica para usuarios.
- Integración más amplia entre inventario, pedidos y ventas.
- Implementación de nuevas operaciones para los servicios web.
- Mejoras de seguridad y autenticación.

## 16. Conclusión

LOTEIM es un proyecto académico desarrollado en Go que permite aplicar los conocimientos adquiridos durante las unidades de programación.

Mediante su estructura modular se separan las responsabilidades de cada funcionalidad, facilitando la organización y el mantenimiento del código.

Durante el desarrollo se aplicaron conceptos de programación funcional, estructuras, métodos, encapsulación, manejo de errores, interfaces, polimorfismo, concurrencia y servicios web.

La implementación de los ocho endpoints permite intercambiar información mediante solicitudes HTTP y JSON, ampliando las posibilidades de evolución del sistema hacia una plataforma de comercio electrónico más completa.


