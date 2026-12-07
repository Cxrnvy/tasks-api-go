# Servicio web de tareas en Go (gorilla/mux)

API REST en memoria para gestionar tareas. Cada tarea tiene `id`, `title`, `description` y `done`.

## Requisitos

- Go 1.22 o superior
- Dependencia: `github.com/gorilla/mux` v1.8.1 (declarada en `go.mod`)

## Cómo ejecutarlo

```bash
go mod tidy        # descarga gorilla/mux y genera go.sum
go test -v ./...   # corre las pruebas
go run .           # levanta el servidor en http://localhost:8080
```

## Endpoints

| Método | Ruta | Descripción |
|---|---|---|
| POST | `/tasks` | Crea una tarea |
| GET | `/tasks` | Lista todas las tareas |
| GET | `/tasks/{id}` | Obtiene una tarea por ID |
| PUT | `/tasks/{id}` | Actualiza una tarea por ID |
| DELETE | `/tasks/{id}` | Elimina una tarea por ID |
| GET | `/tasks/search?title=texto` | Busca tareas cuyo título contenga el texto (sin distinguir mayúsculas) |
| GET | `/tasks/filter?done=true` | Filtra tareas por estado |

## Ejemplos con curl

```bash
curl -X POST localhost:8080/tasks -H "Content-Type: application/json" \
     -d '{"title":"Aprender Go","description":"Usar gorilla/mux"}'

curl localhost:8080/tasks
curl localhost:8080/tasks/1

curl -X PUT localhost:8080/tasks/1 -H "Content-Type: application/json" \
     -d '{"title":"Aprender Go","description":"Terminado","done":true}'

curl "localhost:8080/tasks/search?title=go"
curl "localhost:8080/tasks/filter?done=true"

curl -X DELETE localhost:8080/tasks/1
```

## Códigos de respuesta

- `201 Created` al crear, `200 OK` al consultar o actualizar, `204 No Content` al eliminar
- `400 Bad Request` si el JSON es inválido, falta el título o los parámetros no son válidos
- `404 Not Found` si la tarea no existe
