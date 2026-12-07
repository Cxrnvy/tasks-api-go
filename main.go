package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/gorilla/mux"
)

// Task is the only resource this service handles.
// The json tags decide how each field looks in requests and responses.
type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

// TaskStore keeps everything in memory. A real project would use a database,
// but for this assignment a map plus a mutex is enough. The mutex matters
// because net/http serves every request in its own goroutine.
type TaskStore struct {
	mu     sync.Mutex
	tasks  map[int]Task
	nextID int
}

func NewTaskStore() *TaskStore {
	return &TaskStore{tasks: make(map[int]Task), nextID: 1}
}

// list returns the tasks ordered by ID, since map iteration order is random
// and I want the responses to be predictable.
func (s *TaskStore) list() []Task {
	result := make([]Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		result = append(result, t)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

// ---------- small helpers so the handlers stay short ----------

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// idFromPath reads {id} from the URL and turns it into an int.
func idFromPath(r *http.Request) (int, error) {
	return strconv.Atoi(mux.Vars(r)["id"])
}

// ---------- part 1: basic CRUD ----------

// POST /tasks
func (s *TaskStore) createTask(w http.ResponseWriter, r *http.Request) {
	var t Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(t.Title) == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	s.mu.Lock()
	t.ID = s.nextID // the server picks the ID, whatever the client sent
	s.nextID++
	s.tasks[t.ID] = t
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, t)
}

// GET /tasks
func (s *TaskStore) getTasks(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.list())
}

// GET /tasks/{id}
func (s *TaskStore) getTask(w http.ResponseWriter, r *http.Request) {
	id, err := idFromPath(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be a number")
		return
	}

	s.mu.Lock()
	t, ok := s.tasks[id]
	s.mu.Unlock()

	if !ok {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// PUT /tasks/{id}
func (s *TaskStore) updateTask(w http.ResponseWriter, r *http.Request) {
	id, err := idFromPath(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be a number")
		return
	}

	var t Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(t.Title) == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[id]; !ok {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	t.ID = id // keep the ID from the URL, not from the body
	s.tasks[id] = t
	writeJSON(w, http.StatusOK, t)
}

// DELETE /tasks/{id}
func (s *TaskStore) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := idFromPath(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id must be a number")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.tasks[id]; !ok {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	delete(s.tasks, id)
	w.WriteHeader(http.StatusNoContent)
}

// ---------- part 2: the extension challenge ----------

// GET /tasks/search?title=keyword
// Case-insensitive, so "go" also matches "Learn Go".
func (s *TaskStore) searchTasks(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("title"))
	if query == "" {
		writeError(w, http.StatusBadRequest, "the title query parameter is required")
		return
	}
	query = strings.ToLower(query)

	s.mu.Lock()
	defer s.mu.Unlock()
	found := []Task{}
	for _, t := range s.list() {
		if strings.Contains(strings.ToLower(t.Title), query) {
			found = append(found, t)
		}
	}
	writeJSON(w, http.StatusOK, found)
}

// GET /tasks/filter?done=true|false
func (s *TaskStore) filterTasks(w http.ResponseWriter, r *http.Request) {
	done, err := strconv.ParseBool(r.URL.Query().Get("done"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "done must be true or false")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	found := []Task{}
	for _, t := range s.list() {
		if t.Done == done {
			found = append(found, t)
		}
	}
	writeJSON(w, http.StatusOK, found)
}

// ---------- router ----------

// newRouter wires every route. It lives in its own function so the tests
// can build the same router without starting a real server.
func newRouter(s *TaskStore) *mux.Router {
	r := mux.NewRouter()

	// Heads up: /tasks/search and /tasks/filter must be registered before
	// /tasks/{id}. I also restrict {id} to digits, so "search" can never be
	// mistaken for an ID even if someone reorders these lines later.
	r.HandleFunc("/tasks/search", s.searchTasks).Methods(http.MethodGet)
	r.HandleFunc("/tasks/filter", s.filterTasks).Methods(http.MethodGet)

	r.HandleFunc("/tasks", s.createTask).Methods(http.MethodPost)
	r.HandleFunc("/tasks", s.getTasks).Methods(http.MethodGet)
	r.HandleFunc("/tasks/{id:[0-9]+}", s.getTask).Methods(http.MethodGet)
	r.HandleFunc("/tasks/{id:[0-9]+}", s.updateTask).Methods(http.MethodPut)
	r.HandleFunc("/tasks/{id:[0-9]+}", s.deleteTask).Methods(http.MethodDelete)

	return r
}

func main() {
	store := NewTaskStore()
	addr := ":8080"
	log.Printf("Task service listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, newRouter(store)))
}
