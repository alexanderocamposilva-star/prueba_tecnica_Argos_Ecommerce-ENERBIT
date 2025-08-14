# Ecommerce ENERBIT - Prueba Técnica Backend Go

Este proyecto implementa un sistema de gestión de pedidos para un e-commerce, compuesto por tres microservicios desarrollados en Go, siguiendo una arquitectura de microservicios con comunicación gRPC y HTTP REST.

## 1. Arquitectura del Sistema

El sistema consta de los siguientes microservicios:

- **User Service:** Gestión de usuarios y autenticación (gRPC).
- **Product Service:** Gestión de productos e inventario (HTTP REST).
- **Order Service:** Gestión de pedidos, orquestando la comunicación con User Service y Product Service (HTTP REST).

### Diagrama Conceptual de Comunicación

```
+-----------------+       +-------------------+       +-----------------+
|   User Service  | <---- |   Order Service   | ----> |  Product Service|
|    (gRPC)       |       |   (HTTP REST)     |       |   (HTTP REST)   |
+-----------------+
        ^                         ^
        |                         |
        |                         |
        v                         v
+-----------------+       +-----------------+
|   PostgreSQL    |       |   PostgreSQL    |
| (User Data)     |       | (Product Data)  |
+-----------------+       +-----------------+
```
*Nota: En una arquitectura real, cada servicio tendría su propia base de datos aislada. Para esta prueba, se utiliza una única instancia de PostgreSQL con diferentes tablas para simplificar el setup local.*

## 2. Requisitos Previos

Asegúrate de tener instalado lo siguiente en tu sistema:

*   **Go:** Versión 1.21+ (se ha probado con Go 1.22.4).
*   **PostgreSQL:** Una instancia de PostgreSQL corriendo localmente.
    *   **Credenciales:**
        *   Base de datos: `bdtest`
        *   Usuario: `aosilva`
        *   Contraseña: `9625245`
    *   Asegúrate de que la base de datos `bdtest` exista. Si no, créala: `createdb bdtest`
*   **Herramientas de Go:**
    *   `goose`: Para las migraciones de base de datos.
        ```bash
        go install github.com/pressly/goose/v3/cmd/goose@latest
        ```
    *   `protoc`: El compilador de Protocol Buffers.
        ```bash
        # En sistemas Debian/Ubuntu
        sudo apt update && sudo apt install -y protobuf-compiler
        ```
    *   Plugins de Go para `protoc`:
        ```bash
        go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
        go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
        ```
        Asegúrate de que `$GOPATH/bin` (o `$HOME/go/bin`) esté en tu variable de entorno `PATH`.

## 3. Configuración e Inicio del Proyecto

### 3.1. Estructura del Proyecto

El proyecto está organizado en los siguientes directorios principales:

```
.
├── migrations/             # Contiene las migraciones de base de datos por servicio
│   ├── order-service/
│   ├── product-service/
│   └── user-service/
├── proto/                  # Archivos .proto para la definición de servicios gRPC
├── order-service/          # Microservicio de Órdenes (HTTP REST)
├── product-service/        # Microservicio de Productos (HTTP REST)
└── user-service/           # Microservicio de Usuarios (gRPC)
```

### 3.2. Inicialización de Módulos Go

Desde el directorio raíz del proyecto (`/home/neo/Ecommerce-ENERBIT`), inicializa los módulos Go para cada servicio:

```bash
cd user-service && go mod init ecommerce/user-service && cd ..
cd product-service && go mod init ecommerce/product-service && cd ..
cd order-service && go mod init ecommerce/order-service && cd ..
```

### 3.3. Generación de Código gRPC

El `user-service` utiliza gRPC. Necesitas generar el código Go a partir del archivo `.proto`.

Desde el directorio raíz del proyecto (`/home/neo/Ecommerce-ENERBIT`):

```bash
# Asegúrate de que los plugins de protoc estén en tu PATH, por ejemplo:
# export PATH=$PATH:$(go env GOPATH)/bin

# Generar código para user-service
mkdir -p user-service/proto
protoc --proto_path=proto --go_out=user-service --go-grpc_out=user-service proto/user.proto
```

### 3.4. Aplicar Migraciones de Base de Datos

Aplica las migraciones para cada servicio. Asegúrate de que tu instancia de PostgreSQL esté corriendo y la base de datos `bdtest` exista.

Desde el directorio raíz del proyecto (`/home/neo/Ecommerce-ENERBIT`):

```bash
# Migraciones para User Service
cd migrations/user-service && \
/home/neo/go/bin/goose postgres "postgres://aosilva:9625245@localhost:5432/bdtest?sslmode=disable" up && \
cd ../..

# Migraciones para Product Service
cd migrations/product-service && \
/home/neo/go/bin/goose postgres "postgres://aosilva:9625245@localhost:5432/bdtest?sslmode=disable" up && \
cd ../..

# Migraciones para Order Service
cd migrations/order-service && \
/home/neo/go/bin/goose postgres "postgres://aosilva:9625245@localhost:5432/bdtest?sslmode=disable" up && \
cd ..
```

### 3.5. Instalar Dependencias Go

Instala las dependencias para cada servicio. Desde el directorio raíz del proyecto:

```bash
cd user-service && go mod tidy && go get google.golang.org/grpc github.com/uptrace/bun github.com/uptrace/bun/dialect/pgdialect github.com/uptrace/bun/driver/pgdriver golang.org/x/crypto github.com/sirupsen/logrus && cd ..
cd product-service && go mod tidy && go get github.com/gin-gonic/gin github.com/uptrace/bun github.com/uptrace/bun/dialect/pgdialect github.com/uptrace/bun/driver/pgdriver github.com/sirupsen/logrus github.com/google/uuid && cd ..
cd order-service && go mod tidy && go get github.com/gin-gonic/gin github.com/uptrace/bun github.com/uptrace/bun/dialect/pgdialect github.com/uptrace/bun/driver/pgdriver github.com/sirupsen/logrus github.com/google/uuid google.golang.org/grpc golang.org/x/net && cd ..
```

### 3.6. Ejecutar los Microservicios

Abre tres terminales separadas. En cada terminal, navega al directorio del servicio correspondiente y ejecútalo:

**Terminal 1: User Service**
```bash
cd /home/neo/Ecommerce-ENERBIT/user-service
go run .
```
*   Escucha en: `localhost:50051` (gRPC)

**Terminal 2: Product Service**
```bash
cd /home/neo/Ecommerce-ENERBIT/product-service
go run .
```
*   Escucha en: `localhost:8080` (HTTP REST)

**Terminal 3: Order Service**
```bash
cd /home/neo/Ecommerce-ENERBIT/order-service
go run .
```
*   Escucha en: `localhost:8081` (HTTP REST)

## 4. Documentación de API

### 4.1. gRPC (User Service)

La documentación del servicio gRPC se define directamente en el archivo Protocol Buffer:
*   `proto/user.proto`

### 4.2. HTTP REST (Product Service y Order Service)

Para los servicios HTTP REST, se recomienda generar documentación OpenAPI/Swagger.

**Instalación de `swag`:**
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

**Generar documentación para Product Service:**
```bash
cd product-service
swag init -g main.go
cd ..
```
Esto generará un directorio `docs` con los archivos Swagger JSON/YAML y HTML.

**Generar documentación para Order Service:**
```bash
cd order-service
swag init -g main.go
cd ..
```
Esto generará un directorio `docs` con los archivos Swagger JSON/YAML y HTML.

Para visualizar la documentación, puedes usar `gin-swagger` (ya integrado en el código, solo necesitas añadir las rutas) o abrir los archivos `index.html` generados en tu navegador.

## 5. Pruebas

### 5.1. Pruebas Unitarias

Las pruebas unitarias se encuentran en los archivos `_test.go` dentro de cada paquete de servicio.

**Configuración de la Base de Datos de Pruebas:**
Las pruebas unitarias para los servicios `user-service`, `product-service` y `order-service` están configuradas para ejecutarse contra una base de datos de pruebas PostgreSQL llamada `bdtestmockito`.

Asegúrate de que la base de datos `bdtestmockito` esté accesible en la siguiente URL:
`postgres://aosilva:9625245@localhost:5432/bdtestmockito?sslmode=disable`

**Ejecución de Pruebas:**

Para ejecutar las pruebas de un servicio específico, navega al directorio de dicho servicio y ejecuta el comando `go test -v`.

*   **Para `user-service`:**
    ```bash
    cd user-service
    go test -v
    ```

*   **Para `product-service`:**
    ```bash
    cd product-service
    go test -v
    ```

*   **Para `order-service`:**
    ```bash
    cd order-service
    go test -v
    ```

**Nota:** Las pruebas de `order-service` utilizan mocks para las interacciones con `user-service` (gRPC) y `product-service` (HTTP REST), lo que permite probar la lógica de `order-service` de forma aislada sin necesidad de que los otros servicios estén corriendo.

**Ejecutar todas las pruebas:**
Desde el directorio raíz del proyecto:
```bash
go test ./... -v -cover
```

**Ejecutar pruebas de un servicio específico (ej. User Service):**
```bash
cd user-service
go test ./... -v -cover
```

### 5.2. Cobertura de Código

La cobertura mínima requerida es del 60%. Puedes verificar la cobertura después de ejecutar las pruebas:
```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```
Esto abrirá un reporte de cobertura interactivo en tu navegador.

## 6. Entregables

*   **Código fuente:** Repositorio Git con el código completo.
*   **Documentación:** `README.md` y la documentación Swagger/OpenAPI generada.
*   **Instrucciones de despliegue:** Las instrucciones de ejecución local y la base para la contenerización (Dockerfiles, si se implementan).

---