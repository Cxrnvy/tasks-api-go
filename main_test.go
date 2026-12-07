package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// doRequest fires a request at the router and hands back the recorder,
// so each test reads almost like a curl command.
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

	// create
	rec := doRequest(t, router, "POST", "/tasks", `{"title":"Learn Go","description":"gorilla/mux"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d", rec.Code)
	}
	var created Task
	json.Unmarshal(rec.Body.Bytes(), &created)
	if created.ID != 1 {
		t.Fatalf("create: expected id 1, got %d", created.ID)
	}

	// empty title should be rejected
	if rec := doRequest(t, router, "POST", "/tasks", `{"title":""}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty title: expected 400, got %d", rec.Code)
	}

	// get all
	rec = doRequest(t, router, "GET", "/tasks", "")
	var all []Task
	json.Unmarshal(rec.Body.Bytes(), &all)
	if len(all) != 1 {
		t.Fatalf("get all: expected 1 task, got %d", len(all))
	}

	// get one
	if rec := doRequest(t, router, "GET", "/tasks/1", ""); rec.Code != http.StatusOK {
		t.Fatalf("get one: expected 200, got %d", rec.Code)
	}
	if rec := doRequest(t, router, "GET", "/tasks/99", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("get missing: expected 404, got %d", rec.Code)
	}

	// update
	rec = doRequest(t, router, "PUT", "/tasks/1", `{"title":"Learn Go well","done":true}`)
	var updated Task
	json.Unmarshal(rec.Body.Bytes(), &updated)
	if rec.Code != http.StatusOK || !updated.Done || updated.ID != 1 {
		t.Fatalf("update: unexpected result %d %+v", rec.Code, updated)
	}

	// delete, then make sure it is really gone
	if rec := doRequest(t, router, "DELETE", "/tasks/1", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: expected 204, got %d", rec.Code)
	}
	if rec := doRequest(t, router, "GET", "/tasks/1", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("after delete: expected 404, got %d", rec.Code)
	}
}

func TestSearchAndFilter(t *testing.T) {
	router := newRouter(NewTaskStore())
	doRequest(t, router, "POST", "/tasks", `{"title":"Learn Go","done":false}`)
	doRequest(t, router, "POST", "/tasks", `{"title":"Study calculus","done":true}`)
	doRequest(t, router, "POST", "/tasks", `{"title":"Go project report","done":true}`)

	// search is case-insensitive: "go" should hit both Go tasks
	rec := doRequest(t, router, "GET", "/tasks/search?title=go", "")
	var found []Task
	json.Unmarshal(rec.Body.Bytes(), &found)
	if len(found) != 2 {
		t.Fatalf("search: expected 2 tasks, got %d", len(found))
	}

	// done=true should return the two finished ones
	rec = doRequest(t, router, "GET", "/tasks/filter?done=true", "")
	json.Unmarshal(rec.Body.Bytes(), &found)
	if len(found) != 2 {
		t.Fatalf("filter true: expected 2 tasks, got %d", len(found))
	}

	rec = doRequest(t, router, "GET", "/tasks/filter?done=false", "")
	json.Unmarshal(rec.Body.Bytes(), &found)
	if len(found) != 1 {
		t.Fatalf("filter false: expected 1 task, got %d", len(found))
	}

	// bad inputs
	if rec := doRequest(t, router, "GET", "/tasks/filter?done=maybe", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad filter: expected 400, got %d", rec.Code)
	}
	if rec := doRequest(t, router, "GET", "/tasks/search", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty search: expected 400, got %d", rec.Code)
	}
}
