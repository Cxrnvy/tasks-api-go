package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func doRequest(t *testing.T, h http.Handler, method, url, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, url, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCRUD(t *testing.T) {
	router := newRouter(NewTaskStore())

	rec := doRequest(t, router, "POST", "/tasks", `{"title":"Aprender Go","description":"gorilla/mux"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("crear: se esperaba 201, llego %d", rec.Code)
	}
	var created Task
	json.Unmarshal(rec.Body.Bytes(), &created)
	if created.ID != 1 {
		t.Fatalf("crear: se esperaba id 1, llego %d", created.ID)
	}

	if rec := doRequest(t, router, "POST", "/tasks", `{"title":""}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("titulo vacio: se esperaba 400, llego %d", rec.Code)
	}

	rec = doRequest(t, router, "GET", "/tasks", "")
	var all []Task
	json.Unmarshal(rec.Body.Bytes(), &all)
	if len(all) != 1 {
		t.Fatalf("listar: se esperaba 1 tarea, llegaron %d", len(all))
	}

	if rec := doRequest(t, router, "GET", "/tasks/1", ""); rec.Code != http.StatusOK {
		t.Fatalf("obtener: se esperaba 200, llego %d", rec.Code)
	}
	if rec := doRequest(t, router, "GET", "/tasks/99", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("no existe: se esperaba 404, llego %d", rec.Code)
	}

	rec = doRequest(t, router, "PUT", "/tasks/1", `{"title":"Aprender Go bien","done":true}`)
	var updated Task
	json.Unmarshal(rec.Body.Bytes(), &updated)
	if rec.Code != http.StatusOK || !updated.Done || updated.ID != 1 {
		t.Fatalf("actualizar: resultado raro %d %+v", rec.Code, updated)
	}

	if rec := doRequest(t, router, "DELETE", "/tasks/1", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("eliminar: se esperaba 204, llego %d", rec.Code)
	}
	if rec := doRequest(t, router, "GET", "/tasks/1", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("despues de eliminar: se esperaba 404, llego %d", rec.Code)
	}
}

func TestSearchAndFilter(t *testing.T) {
	router := newRouter(NewTaskStore())
	doRequest(t, router, "POST", "/tasks", `{"title":"Aprender Go","done":false}`)
	doRequest(t, router, "POST", "/tasks", `{"title":"Estudiar calculo","done":true}`)
	doRequest(t, router, "POST", "/tasks", `{"title":"Informe de Go","done":true}`)

	rec := doRequest(t, router, "GET", "/tasks/search?title=go", "")
	var found []Task
	json.Unmarshal(rec.Body.Bytes(), &found)
	if len(found) != 2 {
		t.Fatalf("buscar: se esperaban 2 tareas, llegaron %d", len(found))
	}

	rec = doRequest(t, router, "GET", "/tasks/filter?done=true", "")
	json.Unmarshal(rec.Body.Bytes(), &found)
	if len(found) != 2 {
		t.Fatalf("filtro true: se esperaban 2 tareas, llegaron %d", len(found))
	}

	rec = doRequest(t, router, "GET", "/tasks/filter?done=false", "")
	json.Unmarshal(rec.Body.Bytes(), &found)
	if len(found) != 1 {
		t.Fatalf("filtro false: se esperaba 1 tarea, llegaron %d", len(found))
	}

	if rec := doRequest(t, router, "GET", "/tasks/filter?done=quizas", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("filtro invalido: se esperaba 400, llego %d", rec.Code)
	}
	if rec := doRequest(t, router, "GET", "/tasks/search", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("busqueda vacia: se esperaba 400, llego %d", rec.Code)
	}
}
