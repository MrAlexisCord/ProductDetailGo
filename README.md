# TechnicalTestAPI - Onion Architecture

## 📋 Documentación Funcional

### Propósito del Sistema
Sistema de gestión de productos estilo e-commerce (inspirado en MercadoLibre) que permite la administración completa del catálogo de productos, categorías y marcas con capacidades avanzadas de consulta y creación.

### Requerimientos Funcionales

#### RF001 - Gestión de Productos
**Como** usuario del sistema
**Quiero** poder gestionar productos en el catálogo
**Para** mantener una oferta actualizada de productos

**Criterios de Aceptación:**
- ✅ Crear productos con información completa (título, descripción, precio, inventario)
- ✅ Consultar detalles específicos de un producto por ID
- ✅ Listar productos con filtros y paginación
- ✅ Validar integridad referencial con categorías, marcas y vendedores
- ✅ Generar IDs únicos en formato MLU (ejemplo: MLU123456789)

#### RF002 - Gestión de Categorías
**Como** administrador del sistema
**Quiero** organizar productos en categorías jerárquicas
**Para** facilitar la navegación y búsqueda

**Criterios de Aceptación:**
- ✅ Estructura jerárquica de categorías (padre-hijo)
- ✅ Consultar categorías con subcategorías
- ✅ Listar todas las categorías disponibles

#### RF003 - Gestión de Marcas
**Como** administrador del sistema
**Quiero** gestionar marcas de productos
**Para** organizar y filtrar por fabricante

**Criterios de Aceptación:**
- ✅ Listar todas las marcas disponibles
- ✅ Consultar detalles específicos de una marca

#### RF004 - Monitoreo del Sistema
**Como** administrador de infraestructura
**Quiero** monitorear el estado del sistema
**Para** asegurar disponibilidad y rendimiento

**Criterios de Aceptación:**
- ✅ Endpoint de health check
- ✅ Documentación interactiva Swagger
- ✅ Respuestas estandarizadas con formato WrapperResponse

## 🏗️ Documentación Técnica

### Arquitectura del Sistema

El sistema implementa **Onion Architecture** con **CQRS (Command Query Responsibility Segregation)** y un patrón **MediatR** personalizado, siguiendo principios de separación de responsabilidades y inversión de dependencias.

#### Diagrama de Arquitectura C4 - Nivel 1 (Contexto del Sistema)

```mermaid
C4Context
    title Sistema de Gestión de Productos - Contexto

    Person(admin, "Administrador", "Gestiona productos, categorías y marcas")
    Person(client, "Cliente API", "Consume endpoints del catálogo")
    Person(frontend, "Aplicación Frontend", "Interfaz de usuario")
    
    System(api, "TechnicalTestAPI", "API REST para gestión de catálogo de productos")
    SystemDb(database, "Base de Datos", "SQLite In-Memory")
    
    Rel(admin, api, "Gestiona catálogo", "HTTPS/REST")
    Rel(client, api, "Consulta productos", "HTTPS/REST")
    Rel(frontend, api, "Integración", "HTTPS/REST")
    Rel(api, database, "Persiste datos", "GORM/SQLite")
```

#### Diagrama de Arquitectura C4 - Nivel 2 (Contenedores)

```mermaid
C4Container
    title Sistema de Gestión de Productos - Contenedores

    Person(user, "Usuario", "Consumidor de la API")
    
    Container_Boundary(c1, "TechnicalTestAPI") {
        Container(api, "API REST", "Go/Gin", "Expone endpoints REST")
        Container(app, "Capa de Aplicación", "Go", "Lógica de negocio, CQRS, MediatR")
        Container(domain, "Capa de Dominio", "Go", "Entidades y reglas de negocio")
        Container(infra, "Infraestructura", "Go/GORM", "Acceso a datos y configuración")
    }
    
    ContainerDb(db, "Base de Datos", "SQLite", "Almacena productos, categorías, marcas")
    
    Rel(user, api, "Consume API", "HTTPS/JSON")
    Rel(api, app, "Envía comandos/queries")
    Rel(app, domain, "Usa entidades")
    Rel(app, infra, "Accede a datos")
    Rel(infra, db, "Lee/Escribe", "SQL")
```

#### Diagrama de Arquitectura C4 - Nivel 3 (Componentes)

```mermaid
C4Component
    title Capa de Aplicación - Componentes

    Container_Boundary(api, "API Layer") {
        Component(controllers, "Controllers", "HTTP Handlers", "ProductController, CategoryController, BrandController")
        Component(middleware, "Middleware", "Cross-cutting", "ErrorHandler, CORS, Logging")
        Component(routes, "Routes", "URL Mapping", "v1_routes.go")
    }
    
    Container_Boundary(app, "Application Layer") {
        Component(mediator, "MediatR", "Pipeline", "PipelineMediator con behaviors")
        Component(handlers, "CQRS Handlers", "Business Logic", "Command/Query Handlers")
        Component(behaviors, "Pipeline Behaviors", "Cross-cutting", "Validation, Logging, Exception")
        Component(contracts, "Contracts", "Interfaces", "Mediator, Repository, Logger")
    }
    
    Container_Boundary(infra, "Infrastructure Layer") {
        Component(persistence, "Persistence", "Data Access", "UnitOfWork, Repositories")
        Component(models, "Models", "Data Models", "Product, Category, Brand")
        Component(config, "Configuration", "Settings", "Viper config management")
    }
    
    Rel(controllers, mediator, "Envía requests")
    Rel(mediator, handlers, "Ejecuta handlers")
    Rel(mediator, behaviors, "Pipeline processing")
    Rel(handlers, persistence, "Accede a datos")
    Rel(persistence, models, "Mapea entidades")
```

#### Diagrama de Arquitectura C4 - Nivel 4 (Código) - Feature Products

```mermaid
C4Component
    title Feature Products - Estructura CQRS

    Container_Boundary(commands, "Commands (Write Side)") {
        Component(createCmd, "CreateProductCommand", "Command", "Datos para crear producto")
        Component(createHandler, "CreateProductCommandHandler", "Handler", "Lógica de creación con validaciones")
    }
    
    Container_Boundary(queries, "Queries (Read Side)") {
        Component(detailQuery, "GetProductDetailQuery", "Query", "Consulta por ID")
        Component(detailHandler, "GetProductDetailQueryHandler", "Handler", "Lógica de consulta detalle")
        Component(listQuery, "GetProductListQuery", "Query", "Consulta con filtros")
        Component(listHandler, "GetProductListQueryHandler", "Handler", "Lógica de listado")
    }
    
    Container_Boundary(controller, "Controller") {
        Component(productCtrl, "ProductController", "HTTP", "GET, POST endpoints")
    }
    
    Container_Boundary(pipeline, "Pipeline Behaviors") {
        Component(validation, "ValidationBehavior", "Behavior", "Valida requests")
        Component(logging, "LoggingBehavior", "Behavior", "Logging de requests/responses")
        Component(exception, "UnhandledExceptionBehavior", "Behavior", "Manejo global de errores")
    }
    
    Rel(productCtrl, createCmd, "POST /products")
    Rel(productCtrl, detailQuery, "GET /products/:id")
    Rel(productCtrl, listQuery, "GET /products")
    Rel(createCmd, createHandler, "via MediatR")
    Rel(detailQuery, detailHandler, "via MediatR")
    Rel(listQuery, listHandler, "via MediatR")
    
    Rel(validation, logging, "Pipeline order 1->2")
    Rel(logging, exception, "Pipeline order 2->0")
```

### Modelo de Datos (MER)

```mermaid
erDiagram
    PRODUCTS ||--o{ PRODUCT_IMAGES : has
    PRODUCTS ||--o{ PRODUCT_ATTRIBUTES : has
    PRODUCTS ||--o{ PRODUCT_VARIATIONS : has
    PRODUCTS ||--o{ PRODUCT_REVIEWS : receives
    PRODUCTS ||--o{ PRODUCT_QUESTIONS : receives
    PRODUCTS ||--o{ SHIPPING_OPTIONS : offers
    
    CATEGORIES ||--o{ PRODUCTS : contains
    CATEGORIES ||--o{ CATEGORIES : "parent-child"
    
    BRANDS ||--o{ PRODUCTS : manufactures
    SELLERS ||--o{ PRODUCTS : sells
    
    PRODUCTS {
        string id PK "MLU123456789"
        string title "Product title"
        string subtitle "Optional subtitle"
        text description "Product description"
        int64 category_id FK
        int64 brand_id FK "Optional"
        int64 seller_id FK
        string condition "new/used/refurbished"
        string listing_type "free/gold/gold_special"
        decimal price "Current price"
        decimal original_price "Optional original price"
        string currency "USD/ARS/EUR"
        int32 available_quantity "Stock available"
        int32 sold_quantity "Units sold"
        string permalink "SEO URL"
        string status "active/paused/closed"
        int64 view_count "Page views"
        int64 favorite_count "Favorites count"
        datetime start_time "Listing start"
        datetime end_time "Optional listing end"
        datetime created_at
        datetime updated_at
        datetime deleted_at "Soft delete"
    }
    
    CATEGORIES {
        int64 id PK
        string name "Category name"
        string slug "URL slug"
        int64 parent_id FK "Optional parent"
        int level "Hierarchy level"
        string path "Full path /electronics/phones"
        bool is_active
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }
    
    BRANDS {
        int64 id PK
        string name "Brand name"
        string slug "URL slug"
        string logo_url "Optional logo"
        string description "Brand description"
        bool is_active
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }
    
    SELLERS {
        int64 id PK
        string name "Seller name"
        string email "Contact email"
        string phone "Contact phone"
        string address "Business address"
        string tax_id "Tax identification"
        bool is_active
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }
```

### Patrones Arquitectónicos Implementados

#### 1. Onion Architecture (Arquitectura Cebolla)
```
┌─────────────────────────────────────────┐
│              HTTP Layer                 │
│  ┌─────────────────────────────────┐    │
│  │         Infrastructure          │    │
│  │    ┌─────────────────────────┐  │    │
│  │    │    Application Layer    │  │    │
│  │    │  ┌─────────────────┐    │  │    │
│  │    │  │  Domain Layer   │    │  │    │
│  │    │  │   (Entities)    │    │  │    │
│  │    │  └─────────────────┘    │  │    │
│  │    │   (CQRS + MediatR)      │  │    │
│  │    └─────────────────────────┘  │    │
│  │               ORM               │    │
│  └─────────────────────────────────┘    │
│            API - Presentati             │
└─────────────────────────────────────────┘
```

#### 2. CQRS (Command Query Responsibility Segregation)
- **Commands**: Operaciones de escritura (CreateProductCommand)
- **Queries**: Operaciones de lectura (GetProductDetailQuery, GetProductListQuery)
- **Handlers**: Procesadores específicos para cada comando/consulta
- **Separación clara**: Read/Write models independientes

#### 3. MediatR Pattern
- **PipelineMediator**: Implementación personalizada del patrón Mediator
- **Pipeline Behaviors**: Validación, Logging, Exception Handling
- **Type Safety**: Registro y envío type-safe con generics de Go
- **Reflection**: Dispatch automático de handlers

#### 4. Repository + Unit of Work
- **IUnitOfWork**: Gestión de transacciones y repositorios
- **Transaction Management**: Begin, Commit, Rollback explícito
- **Repository Caching**: Repositorios cacheados por unidad de trabajo

### Flujo de Creación de un Requerimiento

```mermaid
flowchart TD
    A[Nueva Feature Request] --> B[Análisis de Dominio]
    B --> C[Crear Domain Entity]
    C --> D[Definir Command/Query]
    D --> E[Implementar Handler]
    E --> F[Agregar Validaciones]
    F --> G[Crear Controller]
    G --> H[Registrar en MediatR]
    H --> I[Escribir Tests Unitarios]
    I --> J[Generar Swagger Docs]
    J --> K[Feature Completa]

    subgraph "1. Domain Layer"
        C
    end
    
    subgraph "2. Application Layer"
        D
        E
        F
        H
    end
    
    subgraph "3. API Layer"
        G
        J
    end
    
    subgraph "4. Testing"
        I
    end
```

#### Ejemplo Práctico: CreateProductCommand

**1. Domain Entity (models/product.go)**
```go
type Product struct {
    ID string `gorm:"primaryKey"`
    Title string `gorm:"not null"`
    // ... otros campos
}
```

**2. Command Definition (commands/create_product_command.go)**
```go
type CreateProductCommand struct {
    Title string `json:"title" validate:"required,min=3,max=200"`
    CategoryID int `json:"category_id" validate:"required,gt=0"`
    // ... otros campos
}
```

**3. Handler Implementation (handlers/create_product_command_handler.go)**
```go
func (h *CreateProductCommandHandler) Handle(ctx context.Context, command *commands.CreateProductCommand) (commands.CreateProductResponse, error) {
    // 1. Begin Transaction
    h.unitOfWork.BeginTransaction(ctx)
    
    // 2. Business Validations
    err := h.validateReferentialIntegrity(ctx, command)
    
    // 3. Create Domain Entity
    product := h.mapCommandToEntity(command, productID)
    
    // 4. Persist to Database
    err = h.unitOfWork.GetDatabase().Create(product).Error
    
    // 5. Commit Transaction
    h.unitOfWork.CommitTransaction(ctx)
    
    return response, nil
}
```

**4. Controller Integration (controllers/v1/product_controller.go)**
```go
func (pc *ProductController) CreateProduct(c *gin.Context) {
    response, err := mediator.SendCommand[commands.CreateProductResponse](
        pc.mediator, ctx, &command)
    
    if err != nil {
        c.JSON(400, wrappers.NewErrorResponse[any](err.Error()))
        return
    }
    
    c.JSON(201, wrappers.NewSuccessResponse(response))
}
```

### Variables de Entorno

| Variable | Descripción | Valor por Defecto | Requerida |
|----------|-------------|------------------|-----------|
| `API_KEY` | Clave de autenticación de la API | `default-api-key-change-me` | ✅ |
| `CORS_POLICY_NAME` | Nombre de la política CORS | `DefaultPolicy` | ✅ |
| `CORS_ORIGIN` | Origen permitido para CORS | `*` | ✅ |
| `DEFAULT_CONNECTION` | Cadena de conexión a la DB | `:memory:` | ✅ |
| `DB_TIMEOUT_IN_MINUTES` | Timeout de operaciones DB | `30` | ✅ |

#### Configuración Recomendada por Entorno

**Desarrollo:**
```bash
API_KEY=dev-api-key-123
CORS_ORIGIN=http://localhost:3000
DEFAULT_CONNECTION=:memory:
DB_TIMEOUT_IN_MINUTES=10
```

**Staging:**
```bash
API_KEY=staging-secure-key-456
CORS_ORIGIN=https://staging.app.com
DEFAULT_CONNECTION=./staging.db
DB_TIMEOUT_IN_MINUTES=30
```

**Producción:**
```bash
API_KEY=${SECURE_API_KEY}
CORS_ORIGIN=https://app.com
DEFAULT_CONNECTION=${DATABASE_URL}
DB_TIMEOUT_IN_MINUTES=60
```

### Resumen de Pruebas Unitarias

#### Cobertura Actual: 25 Pruebas Implementadas

**1. API Controllers (7 pruebas)**
- ✅ ProductController: Validación de respuestas, manejo de errores, logging
- ✅ Casos edge: IDs inválidos, productos inexistentes, errores de BD

**2. Application Wrappers (18 pruebas)**
- ✅ WrapperResponse: Success, Error, Validation responses
- ✅ Type Safety: Verificación de tipos genéricos
- ✅ Edge Cases: Mensajes largos, múltiples errores

**Estrategia de Testing:**
```mermaid
graph TD
    A[Unit Tests] --> B[Controllers]
    A --> C[Handlers]
    A --> D[Wrappers]
    A --> E[Domain Logic]
    
    B --> B1[HTTP Responses]
    B --> B2[Error Handling]
    C --> C1[CQRS Logic]
    C --> C2[Validations]
    D --> D1[Response Format]
    E --> E1[Business Rules]
```

#### Arquitectura de Testing
- **Mocks**: gomock para interfaces
- **Fixtures**: Datos de prueba en testutils/fixtures
- **Helpers**: Utilidades comunes en testutils/helpers
- **Assertions**: testify/assert para verificaciones

## 📚 Documentación del API

### Información General
- **Base URL**: `http://localhost:8080/api/v1`
- **Protocolo**: HTTP/HTTPS
- **Formato**: JSON
- **Versionado**: v1 en la URL

### Autenticación
```http
Authorization: Bearer {API_KEY}
# O como header personalizado:
X-API-Key: {API_KEY}
```

### Formato de Respuesta Estándar

Todas las respuestas siguen el formato `WrapperResponse`:

```json
{
  "succeeded": true,
  "message": "Operation completed successfully",
  "data": { /* Response data */ },
  "errors": []
}
```

### Endpoints Disponibles

#### 🏥 Health Check

**GET** `/health`

Verifica el estado del servicio.

**Response 200:**
```json
{
  "status": "healthy",
  "service": "migration-api-go"
}
```

---

#### 📦 Products

##### Crear Producto

**POST** `/api/v1/products`

Crea un nuevo producto en el catálogo.

**Request Body:**
```json
{
  "title": "iPhone 15 Pro Max 256GB",
  "subtitle": "El iPhone más avanzado",
  "description": "Descripción completa del producto...",
  "category_id": 1,
  "brand_id": 1,
  "seller_id": 1,
  "price": 1299.99,
  "original_price": 1499.99,
  "currency": "USD",
  "available_quantity": 10,
  "condition": "new",
  "listing_type": "gold_special"
}
```

**Response 201:**
```json
{
  "succeeded": true,
  "message": "Product created successfully",
  "data": {
    "product_id": "MLU1699123456789",
    "message": "Product created successfully",
    "status": "active"
  },
  "errors": []
}
```

**Response 400 (Validation Error):**
```json
{
  "succeeded": false,
  "message": "Validation failed",
  "data": null,
  "errors": [
    "title is required",
    "price must be greater than 0"
  ]
}
```

##### Obtener Producto por ID

**GET** `/api/v1/products/{id}`

Obtiene los detalles completos de un producto específico.

**Parámetros:**
- `id` (string, requerido): ID único del producto (ej: MLU1699123456789)

**Response 200:**
```json
{
  "succeeded": true,
  "message": null,
  "data": {
    "id": "MLU1699123456789",
    "title": "iPhone 15 Pro Max 256GB",
    "subtitle": "El iPhone más avanzado",
    "description": "Descripción completa...",
    "category_id": 1,
    "brand_id": 1,
    "seller_id": 1,
    "price": 1299.99,
    "original_price": 1499.99,
    "currency": "USD",
    "available_quantity": 10,
    "sold_quantity": 0,
    "condition": "new",
    "listing_type": "gold_special",
    "status": "active",
    "permalink": "/MLU-1699123456789-iphone-15-pro-max-256gb",
    "view_count": 0,
    "favorite_count": 0,
    "start_time": "2025-11-11T10:00:00Z",
    "created_at": "2025-11-11T10:00:00Z",
    "updated_at": "2025-11-11T10:00:00Z",
    "category": {
      "id": 1,
      "name": "Smartphones",
      "slug": "smartphones"
    },
    "brand": {
      "id": 1,
      "name": "Apple",
      "slug": "apple"
    },
    "seller": {
      "id": 1,
      "name": "TechStore"
    }
  },
  "errors": []
}
```

**Response 404:**
```json
{
  "succeeded": false,
  "message": "Product not found",
  "data": null,
  "errors": ["Product with ID MLU1699123456789 not found"]
}
```

##### Listar Productos

**GET** `/api/v1/products`

Obtiene una lista paginada de productos con filtros opcionales.

**Query Parameters:**
- `page` (int, opcional): Número de página (default: 1)
- `limit` (int, opcional): Elementos por página (default: 20, max: 100)
- `category_id` (int, opcional): Filtrar por categoría
- `brand_id` (int, opcional): Filtrar por marca
- `seller_id` (int, opcional): Filtrar por vendedor
- `min_price` (decimal, opcional): Precio mínimo
- `max_price` (decimal, opcional): Precio máximo
- `condition` (string, opcional): new, used, refurbished
- `status` (string, opcional): active, paused, closed
- `search` (string, opcional): Búsqueda en título y descripción

**Ejemplo:** `/api/v1/products?page=1&limit=10&category_id=1&min_price=100&max_price=2000`

**Response 200:**
```json
{
  "succeeded": true,
  "message": null,
  "data": {
    "products": [
      {
        "id": "MLU1699123456789",
        "title": "iPhone 15 Pro Max 256GB",
        "price": 1299.99,
        "currency": "USD",
        "available_quantity": 10,
        "condition": "new",
        "status": "active",
        "category": {
          "id": 1,
          "name": "Smartphones"
        },
        "brand": {
          "id": 1,
          "name": "Apple"
        }
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 10,
      "total": 1,
      "total_pages": 1,
      "has_next": false,
      "has_prev": false
    }
  },
  "errors": []
}
```

---

#### 🏷️ Categories

##### Listar Categorías

**GET** `/api/v1/categories`

Obtiene todas las categorías organizadas jerárquicamente.

**Response 200:**
```json
{
  "succeeded": true,
  "message": null,
  "data": [
    {
      "id": 1,
      "name": "Electronics",
      "slug": "electronics",
      "parent_id": null,
      "level": 0,
      "path": "/electronics",
      "is_active": true,
      "children": [
        {
          "id": 2,
          "name": "Smartphones",
          "slug": "smartphones",
          "parent_id": 1,
          "level": 1,
          "path": "/electronics/smartphones",
          "is_active": true
        }
      ]
    }
  ],
  "errors": []
}
```

##### Obtener Categoría por ID

**GET** `/api/v1/categories/{id}`

Obtiene los detalles de una categoría específica con subcategorías.

**Response 200:**
```json
{
  "succeeded": true,
  "message": null,
  "data": {
    "id": 1,
    "name": "Electronics",
    "slug": "electronics",
    "parent_id": null,
    "level": 0,
    "path": "/electronics",
    "is_active": true,
    "parent": null,
    "children": [
      {
        "id": 2,
        "name": "Smartphones",
        "slug": "smartphones"
      }
    ],
    "products_count": 25
  },
  "errors": []
}
```

---

#### 🏢 Brands

##### Listar Marcas

**GET** `/api/v1/brands`

Obtiene todas las marcas disponibles.

**Response 200:**
```json
{
  "succeeded": true,
  "message": null,
  "data": [
    {
      "id": 1,
      "name": "Apple",
      "slug": "apple",
      "logo_url": "https://example.com/apple-logo.png",
      "description": "Innovative technology company",
      "is_active": true,
      "products_count": 15
    },
    {
      "id": 2,
      "name": "Samsung",
      "slug": "samsung",
      "logo_url": "https://example.com/samsung-logo.png",
      "description": "Leading electronics manufacturer",
      "is_active": true,
      "products_count": 12
    }
  ],
  "errors": []
}
```

##### Obtener Marca por ID

**GET** `/api/v1/brands/{id}`

Obtiene los detalles específicos de una marca.

**Response 200:**
```json
{
  "succeeded": true,
  "message": null,
  "data": {
    "id": 1,
    "name": "Apple",
    "slug": "apple",
    "logo_url": "https://example.com/apple-logo.png",
    "description": "Innovative technology company",
    "is_active": true,
    "created_at": "2025-11-11T10:00:00Z",
    "products_count": 15,
    "price_range": {
      "min": 299.99,
      "max": 1999.99,
      "currency": "USD"
    }
  },
  "errors": []
}
```

---

### Códigos de Estado HTTP

| Código | Descripción | Uso |
|--------|-------------|-----|
| 200 | OK | Operación exitosa |
| 201 | Created | Recurso creado exitosamente |
| 400 | Bad Request | Error en la petición o validación |
| 404 | Not Found | Recurso no encontrado |
| 500 | Internal Server Error | Error interno del servidor |

### Documentación Interactiva

Una vez que el servidor esté ejecutándose, puedes acceder a:

- **Swagger UI**: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)
- **OpenAPI Spec (JSON)**: [http://localhost:8080/swagger/doc.json](http://localhost:8080/swagger/doc.json)
- **Health Check**: [http://localhost:8080/health](http://localhost:8080/health)

### Ejemplos de Integración

#### cURL
```bash
# Crear producto
curl -X POST "http://localhost:8080/api/v1/products" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{
    "title": "MacBook Pro M3",
    "category_id": 1,
    "brand_id": 1,
    "seller_id": 1,
    "price": 1999.99,
    "currency": "USD",
    "available_quantity": 5,
    "condition": "new",
    "listing_type": "gold_special"
  }'

# Obtener productos
curl "http://localhost:8080/api/v1/products?page=1&limit=10" \
  -H "X-API-Key: your-api-key"
```

#### JavaScript/Fetch
```javascript
// Crear producto
const response = await fetch('http://localhost:8080/api/v1/products', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'X-API-Key': 'your-api-key'
  },
  body: JSON.stringify({
    title: 'iPad Air M2',
    category_id: 1,
    brand_id: 1,
    seller_id: 1,
    price: 599.99,
    currency: 'USD',
    available_quantity: 8,
    condition: 'new',
    listing_type: 'gold'
  })
});

const data = await response.json();
console.log(data);
```

#### Python/Requests
```python
import requests

# Crear producto
product_data = {
    "title": "AirPods Pro 2",
    "category_id": 1,
    "brand_id": 1,
    "seller_id": 1,
    "price": 249.99,
    "currency": "USD",
    "available_quantity": 20,
    "condition": "new",
    "listing_type": "gold_special"
}

response = requests.post(
    'http://localhost:8080/api/v1/products',
    json=product_data,
    headers={'X-API-Key': 'your-api-key'}
)

print(response.json())
```

## 🚀 Guía de Ejecución para Reviewers

### Prerrequisitos del Sistema

**1. Verificar Go instalado:**
```bash
go version
# Debe mostrar: go version go1.23.3 (o superior)
```

**2. Si Go no está instalado:**
- **Windows**: Descargar desde https://golang.org/dl/ e instalar el MSI
- **Linux**: `sudo apt install golang-go` o descargar desde golang.org
- **macOS**: `brew install go` o descargar desde golang.org

### Pasos de Ejecución (Método Rápido)

**Para Windows:**
```bash
# Navegar al directorio del proyecto
cd c:\LEMI\Migracion\Go\e0b01601-d0b3-4bc2-8fc6-404d4113c068-v2

# Ejecutar script automático
.\run.bat
```

**Para Linux/macOS:**
```bash
# Navegar al directorio del proyecto
cd /path/to/project

# Dar permisos de ejecución
chmod +x run.sh

# Ejecutar script automático
./run.sh
```

### Pasos de Ejecución (Método Manual)

**1. Instalar dependencias:**
```bash
go mod tidy
```

**2. Generar documentación Swagger:**
```bash
# Windows
.\scripts\generate-docs.bat

# Linux/macOS
./scripts/generate-docs.sh
```

**3. Ejecutar la aplicación:**
```bash
# Opción 1: Ejecutar directamente
go run cmd/api/main.go

# Opción 2: Compilar y ejecutar
go build cmd/api/main.go
.\main.exe        # Windows
./main            # Linux/macOS

# Opción 3: Compilar con nombre específico
go build -o api.exe cmd/api/main.go    # Windows
go build -o api cmd/api/main.go        # Linux/macOS
```

### Verificar que la Aplicación Funciona

**1. Health Check:**
```bash
# El servidor debe estar corriendo en puerto 8080
curl http://localhost:8080/health

# Respuesta esperada:
# {"status":"healthy","service":"migration-api-go"}
```

**2. Acceso a Swagger UI:**
- Abrir navegador en: http://localhost:8080/swagger/index.html
- Debe mostrar la documentación interactiva del API

**3. Probar endpoint de productos:**
```bash
curl http://localhost:8080/api/v1/products
```

### Ejecutar Pruebas Unitarias

```bash
# Ejecutar todas las pruebas
go test ./... -v

# Ejecutar con cobertura
go test -cover ./...

# Resultado esperado: todas las pruebas deben pasar (25/25)
```

### Variables de Entorno (Opcionales)

Las siguientes variables se configuran automáticamente con valores por defecto:

```bash
# Para desarrollo local (valores por defecto)
API_KEY=default-api-key-change-me
CORS_ORIGIN=*
DEFAULT_CONNECTION=:memory:
DB_TIMEOUT_IN_MINUTES=30
```

### Troubleshooting Común

**Error "puerto 8080 en uso":**
```bash
# Windows
netstat -ano | findstr :8080
taskkill /F /PID [PID_NUMBER]

# Linux/macOS
lsof -i :8080
kill -9 [PID_NUMBER]
```

**Error "swag command not found":**
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

**Error de compilación:**
```bash
# Limpiar cache y reinstalar dependencias
go clean -modcache
go mod tidy
go mod download

# Si persiste, verificar la estructura:
go build cmd/api/main.go     # Debe compilar sin errores
```

**Error "cannot find main module":**
```bash
# Asegurar que estás en el directorio correcto del proyecto
pwd                          # Linux/macOS
echo %cd%                   # Windows

# Debe mostrar el directorio que contiene go.mod
ls go.mod                   # Linux/macOS
dir go.mod                  # Windows
```

### Salida Esperada al Ejecutar

Al ejecutar exitosamente con `go run cmd/api/main.go`, deberías ver:
```
time=2025-11-11T11:06:41.618-05:00 level=INFO msg="Configuring application dependencies"
time=2025-11-11T11:06:41.655-05:00 level=INFO msg="In-memory database connection established"
time=2025-11-11T11:06:41.708-05:00 level=DEBUG msg="Auto-migration, indexes and triggers completed"
time=2025-11-11T11:06:41.708-05:00 level=INFO msg="Database migration completed successfully"
time=2025-11-11T11:06:41.708-05:00 level=INFO msg="🌱 Database is empty, starting comprehensive seed..."
time=2025-11-11T11:06:41.712-05:00 level=INFO msg="✅ Minimal database seeding completed successfully!"
time=2025-11-11T11:06:41.712-05:00 level=DEBUG msg="Behavior registered" behaviorType=*behaviors.UnhandledExceptionBehavior order=0
time=2025-11-11T11:06:41.712-05:00 level=DEBUG msg="Behavior registered" behaviorType=*behaviors.ValidationBehavior order=1
time=2025-11-11T11:06:41.712-05:00 level=DEBUG msg="Behavior registered" behaviorType=*behaviors.LoggingBehavior order=2
time=2025-11-11T11:06:41.712-05:00 level=DEBUG msg="Handler registered" requestType=*queries.GetProductDetailQuery handlerType=*handlers.GetProductDetailQueryHandler
time=2025-11-11T11:06:41.712-05:00 level=DEBUG msg="Handler registered" requestType=*queries.GetProductListQuery handlerType=*handlers.GetProductListQueryHandler
time=2025-11-11T11:06:41.712-05:00 level=DEBUG msg="Handler registered" requestType=*commands.CreateProductCommand handlerType=*handlers.CreateProductCommandHandler
time=2025-11-11T11:06:41.712-05:00 level=DEBUG msg="Handler registered" requestType=*queries.GetCategoryListQuery handlerType=*handlers.GetCategoryListQueryHandler
time=2025-11-11T11:06:41.712-05:00 level=DEBUG msg="Handler registered" requestType=*queries.GetCategoryDetailQuery handlerType=*handlers.GetCategoryDetailQueryHandler
time=2025-11-11T11:06:41.712-05:00 level=INFO msg="Mediator configured with behaviors and handlers"
[GIN-debug] [WARNING] Running in "debug" mode. Switch to "release" mode in production.
[GIN-debug] GET    /swagger/*any             --> github.com/swaggo/gin-swagger.CustomWrapHandler.func1 (5 handlers)
[GIN-debug] GET    /api/v1/products/:id      --> project/internal/api/controllers/v1.(*ProductController).GetProductDetail-fm (5 handlers)
[GIN-debug] GET    /api/v1/products          --> project/internal/api/controllers/v1.(*ProductController).GetProductList-fm (5 handlers)
[GIN-debug] POST   /api/v1/products          --> project/internal/api/controllers/v1.(*ProductController).CreateProduct-fm (5 handlers)
[GIN-debug] GET    /api/v1/categories        --> project/internal/api/controllers/v1.(*CategoryController).GetCategoryList-fm (5 handlers)
[GIN-debug] GET    /api/v1/categories/:id    --> project/internal/api/controllers/v1.(*CategoryController).GetCategoryDetail-fm (5 handlers)
[GIN-debug] GET    /api/v1/brands            --> project/internal/api/controllers/v1.(*BrandController).GetBrandList-fm (5 handlers)
[GIN-debug] GET    /api/v1/brands/:id        --> project/internal/api/controllers/v1.(*BrandController).GetBrandDetail-fm (5 handlers)
time=2025-11-11T11:06:41.714-05:00 level=INFO msg="V1 API routes configured successfully"
[GIN-debug] GET    /health                   --> main.setupServer.func2 (5 handlers)
time=2025-11-11T11:06:41.715-05:00 level=INFO msg="Application configured successfully"
2025/11/11 11:06:41 Starting server on :8080
[GIN-debug] Listening and serving HTTP on :8080
```

**Indicadores de éxito:**
- ✅ "Database migration completed successfully"
- ✅ "Minimal database seeding completed successfully!"
- ✅ "Mediator configured with behaviors and handlers"
- ✅ "V1 API routes configured successfully"
- ✅ "Starting server on :8080"
- ✅ "Listening and serving HTTP on :8080"

### Endpoints Disponibles para Testing

Una vez ejecutándose, estos endpoints estarán disponibles:

| Método | URL | Descripción |
|--------|-----|-------------|
| GET | `/health` | Health check del servicio |
| GET | `/swagger/index.html` | Documentación Swagger |
| GET | `/api/v1/products` | Listar productos |
| GET | `/api/v1/products/{id}` | Detalle de producto |
| POST | `/api/v1/products` | Crear producto |
| GET | `/api/v1/categories` | Listar categorías |
| GET | `/api/v1/categories/{id}` | Detalle de categoría |
| GET | `/api/v1/brands` | Listar marcas |
| GET | `/api/v1/brands/{id}` | Detalle de marca |

## 🚀 Quick Start

### Prerequisitos

1. **Go 1.23.3 o superior**
   - Descarga desde: https://golang.org/dl/
   - Verifica la instalación: `go version`

### Ejecución Rápida

**Windows:**
```bash
run.bat
```

**Linux/Mac:**
```bash
chmod +x run.sh
./run.sh
```

**Manual:**
```bash
# Instalar dependencias
go mod tidy

# Generar documentación Swagger
./scripts/generate-docs.sh   # Linux/Mac
./scripts/generate-docs.bat  # Windows

# Ejecutar aplicación
go run cmd/api/main.go
```

## 🧪 Testing

```bash
# Run unit tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test ./internal/application/...
```

## 🎯 Características Clave

- ✅ **Onion Architecture + CQRS**: Separación completa de responsabilidades
- ✅ **MediatR Pattern**: Pipeline de processing con behaviors
- ✅ **Type Safety**: Generics de Go para type-safe operations
- ✅ **Transaction Management**: Unit of Work con transacciones explícitas
- ✅ **Validation Pipeline**: Validaciones automáticas con tags
- ✅ **Error Handling**: Middleware global con responses estandarizadas
- ✅ **API Documentation**: Swagger/OpenAPI autogenerado
- ✅ **Testing**: Cobertura completa con mocks y fixtures
- ✅ **Configuration**: Variables de entorno con valores por defecto
- ✅ **Database**: SQLite in-memory con seeding automático