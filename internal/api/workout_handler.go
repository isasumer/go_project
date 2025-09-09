package api

import (
	"encoding/json"
	"fmt"
	"goProject/internal/store"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type WorkoutHandler struct {
	WorkoutStore store.WorkoutStore
}

func NewWorkoutHandler(workoutStore store.WorkoutStore) *WorkoutHandler {
	return &WorkoutHandler{WorkoutStore: workoutStore}
}

func (wh *WorkoutHandler) HandleGetWorkoutsByID(w http.ResponseWriter, r *http.Request) {
	paramsWorkoutId := chi.URLParam(r, "id")

	if paramsWorkoutId == "" {
		http.NotFound(w, r)
		return
	}

	workoutId, err := strconv.ParseInt(paramsWorkoutId, 10, 64)

	if err != nil {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "Workout ID: %d", workoutId)

}

func (wh *WorkoutHandler) HandleCreateWorkout(w http.ResponseWriter, r *http.Request) {

	if wh.WorkoutStore == nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		log.Println("WorkoutStore is not initialized")
		return
	}

	var workout store.Workout
	err := json.NewDecoder(r.Body).Decode(&workout)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		log.Println("Error decoding workout:", err)
		return
	}

	createWorkout, err := wh.WorkoutStore.CreateWorkout(&workout)
	if err != nil {
		http.Error(w, "Error creating workout", http.StatusInternalServerError)
		log.Println("Error creating workout:", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(createWorkout)

}
