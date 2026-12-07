# LOTEIM — Sistema de Gestión de E-commerce

## Descripción
LOTEIM es un sistema de gestión de comercio electrónico desarrollado para administrar la comercialización de cortinas, pérgolas y toldos.

El sistema permitirá gestionar productos, clientes, inventario de materiales, carritos de compra, pedidos y ventas.

## Objetivo
Desarrollar un sistema utilizando Go (Golang), aplicando los conocimientos de programación de las unidades 1 y 2 y el paradigma de programación funcional.

## Productos
- Cortinas zebra.
- Cortinas tradicionales.
- Cortinas paneladas.
- Cortinas enrollables.
- Cortinas romanas.
- Cortinas para claraboyas.
- Pérgolas.
- Toldos.

## Tecnologías
- Go (Golang).
- Visual Studio Code.
- Git y GitHub.

## Paradigma de programación
El sistema aplicará principios de programación funcional en las operaciones correspondientes, mediante funciones reutilizables, cálculos independientes y separación de responsabilidades.

## Módulos
1. Gestión de productos.
2. Gestión de clientes.
3. Gestión de inventario.
4. Carrito de compras.
5. Gestión de pedidos.
6. Gestión de ventas.

## Documentación
La planificación y documentación de las funcionalidades del sistema se encuentran en la carpeta `documentacion/`.

## Autor
Proyecto académico desarrollado individualmente.

## Desarrollo del sistema

El desarrollo de LOTEIM se realizará utilizando el lenguaje Go (Golang) y Visual Studio Code, aplicando los conocimientos adquiridos en las unidades académicas.

### Unidad 1 y Unidad 2
Se utilizarán los siguientes contenidos:
- Sintaxis de Go.
- Condicionales y estructuras iterativas.
- Funciones y paquetes.
- Arrays, slices y maps.

### Unidad 3: Programación orientada a objetos en Go

Se incorporarán los siguientes conceptos:

**1. Encapsulación**
- Protección de los atributos de las estructuras.
- Implementación de métodos setter.
- Validación de datos antes de modificar los atributos.

**2. Manejo de errores**
- Validación de precios y cantidades.
- Control de códigos duplicados.
- Gestión de errores en las operaciones del sistema.

**3. Interfaces**
- Creación de interfaces para definir comportamientos.
- Implementación de interfaces en las estructuras.
- Aplicación del polimorfismo mediante interfaces.

### Enfoque de programación

El sistema aplicará programación funcional en las operaciones correspondientes, procurando utilizar funciones reutilizables, cálculos independientes y separación de responsabilidades.

### Entorno de desarrollo
- Lenguaje: Go (Golang).
- IDE: Visual Studio Code.
- Control de versiones: Git y GitHub.

## Módulos del sistema

El sistema LOTEIM está organizado en diferentes módulos, cada uno encargado de una responsabilidad específica. Esta organización permite separar las operaciones, facilitar el mantenimiento y reutilizar el código.

Los módulos contemplados en el proyecto son:

1. Gestión de productos.
2. Gestión de clientes.
3. Gestión de inventario de materiales.
4. Carrito de compras.
5. Gestión de pedidos.
6. Gestión de ventas.

## Estructura del proyecto

El proyecto utiliza una organización por paquetes de Go. Cada carpeta contiene archivos relacionados con una funcionalidad específica.

### Descripción de carpetas y archivos

- **carrito/**: contiene la lógica del carrito de compras, incluyendo la incorporación de productos, actualización de cantidades, cálculo de subtotales y total de compra.

- **clientes/**: define la estructura Cliente y sus atributos, como identificación, nombre, correo electrónico y teléfono. También contiene métodos para consultar y modificar sus datos.

- **gestion_clientes/**: contiene las operaciones para registrar, mostrar, buscar, actualizar y eliminar clientes. Incluye validaciones para evitar identificaciones duplicadas.

- **materiales/**: define la estructura Material, que representa los materiales utilizados por la empresa. Contiene información como código, nombre, unidad de medida y cantidad disponible.

- **gestion_materiales/**: administra el inventario mediante operaciones de registro, consulta, búsqueda, actualización de cantidades y eliminación de materiales.

- **modelos/**: contiene las estructuras principales utilizadas para representar los datos del sistema, como Producto.

- **productos/**: administra el catálogo de productos mediante operaciones de registro, consulta, búsqueda, actualización de precios y eliminación.

- **main.go**: es el punto de entrada del programa. Desde este archivo se importan los paquetes y se ejecutan las operaciones de los diferentes módulos.

- **go.mod**: identifica el módulo de Go y permite organizar las importaciones internas del proyecto.

- **README.md**: contiene la descripción y documentación general del sistema.

- **.gitignore**: especifica los archivos que Git debe ignorar durante el control de versiones.

## Explicación de los módulos implementados

### 1. Gestión de productos

Este módulo permite administrar el catálogo de productos comercializados por LOTEIM.

Cada producto contiene un código identificador, nombre, categoría y precio.

Entre sus operaciones se encuentran:

- Registrar productos.
- Mostrar el catálogo.
- Buscar productos mediante su código.
- Actualizar precios.
- Eliminar productos.
- Comprobar que no existan códigos duplicados.

El modelo del producto se encuentra separado de las operaciones de administración del catálogo.

### 2. Gestión de clientes

Este módulo permite administrar la información de las personas que utilizan el sistema.

Los datos del cliente incluyen identificación, nombre, correo electrónico y teléfono.

Sus operaciones permiten:

- Registrar clientes.
- Mostrar los clientes registrados.
- Buscar clientes por identificación.
- Actualizar nombres, correos y teléfonos.
- Eliminar clientes.
- Validar identificaciones duplicadas y datos obligatorios.

### 3. Gestión de inventario de materiales

Este módulo permite controlar los materiales que utiliza la empresa para sus productos.

Se consideran materiales como telas, tubos de aluminio, cadenas, mecanismos, soportes, perfiles y lonas.

Cada material posee un código, nombre, unidad de medida y cantidad disponible.

Las operaciones implementadas son:

- Registrar materiales.
- Mostrar el inventario.
- Buscar materiales por código.
- Actualizar las cantidades disponibles.
- Eliminar materiales.
- Validar que las cantidades no sean negativas.

### 4. Carrito de compras

Este módulo permite administrar los productos seleccionados para una compra.

Sus funcionalidades incluyen:

- Crear un carrito vacío.
- Agregar productos.
- Consultar los productos agregados.
- Actualizar cantidades.
- Calcular subtotales.
- Calcular el total de la compra.
- Eliminar productos del carrito.

El cálculo del subtotal se realiza multiplicando el precio del producto por la cantidad seleccionada. El total corresponde a la suma de los subtotales.

### 5. Gestión de pedidos

Este módulo forma parte del alcance del proyecto y está pendiente de desarrollo.

Su finalidad será administrar los pedidos realizados por los clientes y relacionarlos con los productos seleccionados.

### 6. Gestión de ventas

Este módulo forma parte del alcance del proyecto y está pendiente de desarrollo.

Su finalidad será administrar la información correspondiente a las ventas realizadas en el sistema.

## Conceptos de programación aplicados

Durante el desarrollo se utilizan diferentes conceptos del lenguaje Go.

### Unidad 1 y Unidad 2

- Variables y tipos de datos.
- Condicionales.
- Estructuras iterativas.
- Funciones.
- Paquetes e importaciones.
- Arrays.
- Slices.
- Maps.

### Unidad 3: Programación orientada a objetos en Go

Se trabajan conceptos relacionados con la organización de datos y comportamientos:

**Encapsulación**
- Protección de los atributos de las estructuras mediante identificadores no exportados.
- Uso de métodos getters y setters.
- Validación de información antes de modificar atributos.

**Manejo de errores**
- Creación y devolución de errores.
- Validación de precios y cantidades.
- Control de registros duplicados.
- Comprobación de resultados de las operaciones.

**Interfaces y polimorfismo**
- Estudio de interfaces para definir comportamientos.
- Implementación de interfaces en tipos de Go.
- Aplicación del polimorfismo mediante interfaces, según los requerimientos académicos.

## Enfoque de programación funcional

El proyecto busca aplicar principios de programación funcional en las operaciones correspondientes.

Se utilizan funciones reutilizables, parámetros y valores de retorno, cálculos independientes y separación de responsabilidades.

También se procura evitar modificaciones innecesarias de los datos compartidos, utilizando nuevas colecciones cuando corresponde.

## Validaciones y pruebas

Durante el desarrollo se han realizado pruebas para comprobar el funcionamiento de los módulos implementados.

Entre ellas se encuentran:

- Registro de productos y clientes.
- Comprobación de códigos e identificaciones duplicados.
- Búsqueda de registros existentes y no existentes.
- Actualización de precios y datos de clientes.
- Rechazo de precios o cantidades no válidas.
- Registro y actualización de materiales.
- Eliminación de registros.
- Incorporación de productos al carrito.
- Actualización de cantidades y cálculo de totales.

## Almacenamiento de información

En la etapa actual, la información se administra en memoria mediante estructuras y slices de Go.

El proyecto todavía no utiliza una base de datos externa.

## Instalación y ejecución

### Requisitos

- Go instalado.
- Visual Studio Code.
- Extensión de Go para Visual Studio Code (recomendada).

### Ejecución

Abrir una terminal en la carpeta raíz del proyecto y ejecutar:

```bash
go build ./...
```

Para ejecutar el programa:

```bash
go run .
```

## Control de versiones

El proyecto utiliza Git para el seguimiento de los cambios y GitHub como plataforma de alojamiento del repositorio.

Esto permite conservar los avances del desarrollo y mantener un historial de modificaciones.

## Estado actual del proyecto

**Funcionalidades implementadas y probadas:**

- Gestión de productos.
- Gestión de clientes.
- Gestión de inventario de materiales.
- Carrito de compras.

**Funcionalidades pendientes:**

- Gestión de pedidos.
- Gestión de ventas.
- Integración del inventario con los pedidos.
- Menú principal de consola.
- Integración y pruebas generales.


**1.1. Funcionalidades implementadas y probadas:**

1. Gestión de productos.
2. Gestión de clientes.
3. Gestión de inventario de materiales.
4. Carrito de compras.
5. Gestión de pedidos.
6. Gestión de ventas.
7. Validación de datos y control de errores.
8. Aplicación de encapsulamiento mediante estructuras y métodos.
9. Implementación de interfaces y polimorfismo.

**1.2. Funcionalidades pendientes:**

1. Integración del inventario de materiales con los pedidos.
2. Menú principal de consola para acceder a los módulos.
3. Pruebas generales de integración del sistema.
4. Mejoras en las operaciones y validaciones de los módulos.

## 2. Conclusión

LOTEIM es un proyecto académico desarrollado en Go que busca aplicar los conocimientos adquiridos durante las unidades de programación.

Su estructura modular permite separar las responsabilidades de cada parte del sistema y facilita su desarrollo progresivo.

Mediante este proyecto se ponen en práctica conceptos como estructuras, funciones, métodos, paquetes, slices, encapsulamiento, validaciones, manejo de errores, interfaces y polimorfismo.

Además, se aplican principios de programación funcional en las operaciones correspondientes, utilizando funciones reutilizables y separando las responsabilidades del sistema.