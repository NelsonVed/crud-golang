# CRUD Golang - Sistema de Gestión Escolar

## 📋 Descripción

Este proyecto es una **demostración sencilla** de operaciones CRUD (Create, Read, Update, Delete) implementada en **Golang** puro. El sistema gestiona una base de datos escolar con tres entidades principales: **Profesores**, **Clases** y **Estudiantes**.

### ⚠️ Características del Proyecto

- ✅ **Sin frameworks**: Implementado usando solo la biblioteca estándar de Go y el driver de SQL Server
- ✅ **Sin API REST**: Interfaz de consola interactiva para operaciones CRUD
- ✅ **Código simple y educativo**: Ideal para aprender los fundamentos de Go y operaciones con bases de datos
- ✅ **Patrón Repository**: Implementación del patrón de diseño Repository para separación de responsabilidades

## 🏗️ Arquitectura

El proyecto sigue una arquitectura limpia y organizada:

```
CRUD GOLANG/
├── config/          # Configuración de la base de datos
├── console/         # Interfaz de menú interactivo
├── database/        # Scripts SQL de esquema
├── db/              # Conexión a la base de datos
├── models/          # Modelos de datos (entidades)
├── repository/      # Capa de acceso a datos (patrón Repository)
└── main.go         # Punto de entrada de la aplicación
```

## 🗄️ Estructura de la Base de Datos

El sistema utiliza **SQL Server** con las siguientes tablas:

- **Profesores**: Almacena información de los docentes
  - `id_profesor` (PK, auto-incremental)
  - `nombre`, `apellido`, `email` (único)

- **Clases**: Representa los cursos dictados
  - `id_clase` (PK, auto-incremental)
  - `nombre`, `descripcion`
  - `id_profesor` (FK → Profesores)

- **Estudiantes**: Información de los alumnos inscritos
  - `id_estudiante` (PK, auto-incremental)
  - `nombre`, `apellido`, `email` (único)
  - `id_clase` (FK → Clases)

Las relaciones están configuradas con **CASCADE** para mantener la integridad referencial.

## 🚀 Requisitos

- **Go 1.24.3** o superior
- **SQL Server** (local o remoto)
- **Git** (para clonar el repositorio)

## 📦 Instalación

1. **Clonar el repositorio**:
```bash
git clone <url-del-repositorio>
cd CRUD-GOLANG
```

2. **Instalar dependencias**:
```bash
go mod download
```

3. **Configurar la base de datos**:
   - Ejecutar el script `database/schema.sql` en SQL Server
   - Este script crea la base de datos `EscuelaDB` y las tablas necesarias
   - Incluye datos de ejemplo (5 profesores, 5 clases, 10 estudiantes)

## ⚙️ Configuración

La aplicación utiliza variables de entorno para la configuración de la base de datos. Puedes configurarlas o usar los valores por defecto:

### Variables de Entorno (Opcional)

```bash
# Windows (PowerShell)
$env:SQLSERVER_HOST="localhost"
$env:SQLSERVER_PORT="1433"
$env:SQLSERVER_USER="sa"
$env:SQLSERVER_PASSWORD="TuContraseña"
$env:SQLSERVER_DATABASE="EscuelaDB"

# Linux/Mac
export SQLSERVER_HOST="localhost"
export SQLSERVER_PORT="1433"
export SQLSERVER_USER="sa"
export SQLSERVER_PASSWORD="TuContraseña"
export SQLSERVER_DATABASE="EscuelaDB"
```

### Valores por Defecto

Si no se configuran las variables de entorno, la aplicación usará:
- **Host**: `localhost`
- **Puerto**: `1433`
- **Usuario**: `sa`
- **Contraseña**: `Yourpassword`
- **Base de datos**: `EscuelaDB`

> ⚠️ **Importante**: Asegúrate de cambiar la contraseña por defecto en `config/config.go` o usar variables de entorno en producción.

## 🎮 Uso

1. **Ejecutar la aplicación**:
```bash
go run main.go
```

2. **Menú interactivo**:

La aplicación mostrará un menú con las siguientes opciones:

```
=== CRUD Escuela ===
1) Listar profesores
2) Crear profesor
3) Actualizar profesor
4) Eliminar profesor
5) Listar clases
6) Crear clase
7) Actualizar clase
8) Eliminar clase
9) Listar estudiantes
10) Crear estudiante
11) Actualizar estudiante
12) Eliminar estudiante
0) Salir
```

3. **Operaciones disponibles**:
   - **Listar**: Muestra todos los registros de una entidad
   - **Crear**: Agrega un nuevo registro (solicita los datos necesarios)
   - **Actualizar**: Modifica un registro existente por ID
   - **Eliminar**: Elimina un registro por ID

## 📚 Tecnologías Utilizadas

- **Golang 1.24.3**: Lenguaje de programación
- **SQL Server**: Base de datos relacional
- **github.com/microsoft/go-mssqldb**: Driver oficial de Microsoft para SQL Server
- **database/sql**: Paquete estándar de Go para acceso a bases de datos

## 🎯 Características Técnicas

- **Patrón Repository**: Separación clara entre lógica de negocio y acceso a datos
- **Context con timeout**: Todas las operaciones de base de datos tienen un timeout de 5 segundos
- **Manejo de errores**: Implementación robusta con mensajes descriptivos
- **Pool de conexiones**: Configuración optimizada de conexiones a la base de datos
- **Validación de operaciones**: Verificación de filas afectadas en updates y deletes

## 📝 Ejemplo de Uso

```
=== CRUD Escuela ===
Elige una opción: 1

[1] Ana Torres - ana.torres@escuela.local
[2] Luis Ramírez - luis.ramirez@escuela.local
[3] María Gómez - maria.gomez@escuela.local
[4] Carlos Mendoza - carlos.mendoza@escuela.local
[5] Patricia Salas - patricia.salas@escuela.local
```

## 🔧 Compilación

Para generar un ejecutable:

```bash
go build -o crud-escuela.exe
```

Luego ejecutar:
```bash
./crud-escuela.exe
```

## 📖 Estructura del Código

### Modelos (`models/entities.go`)
Define las estructuras de datos: `Profesor`, `Clase`, `Estudiante`

### Repositorios (`repository/`)
Implementa el patrón Repository con métodos CRUD:
- `ProfesorRepository`: Operaciones sobre profesores
- `ClaseRepository`: Operaciones sobre clases
- `EstudianteRepository`: Operaciones sobre estudiantes

### Consola (`console/menu.go`)
Interfaz de usuario interactiva que coordina las operaciones

### Configuración (`config/config.go`)
Gestión de configuración de base de datos con variables de entorno

### Conexión (`db/connection.go`)
Manejo de conexión a SQL Server con pool de conexiones

## ⚠️ Limitaciones y Consideraciones

Este proyecto es una **demostración educativa** y tiene las siguientes limitaciones:

- ❌ No incluye validación de datos de entrada
- ❌ No tiene autenticación ni autorización
- ❌ No implementa transacciones complejas
- ❌ No tiene manejo de errores de integridad referencial personalizado
- ❌ Interfaz de consola básica (sin colores ni formato avanzado)

## 🤝 Contribuciones

Este es un proyecto educativo. Siéntete libre de:
- Hacer fork del proyecto
- Proponer mejoras
- Reportar issues
- Compartir tus propias implementaciones

## 📄 Licencia

Este proyecto es de código abierto y está disponible para fines educativos.

## 👨‍💻 Autor

Desarrollado como demostración de CRUD en Golang.

---

**Nota**: Este proyecto busca ser una referencia simple y clara para entender cómo implementar operaciones CRUD en Go sin depender de frameworks externos, ideal para principiantes que quieren aprender los fundamentos del lenguaje y el acceso a bases de datos.

