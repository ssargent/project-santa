package server

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"project-santa/internal/data"
)

// Router sets up the chi router with all handlers.
func Router(store data.Store) http.Handler {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	r.Get("/families/{familyID}", handleFamilyDetail(store))
	r.Get("/members/{memberID}/families", handleMemberAssignments(store))

	return r
}

func handleFamilyDetail(store data.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		familyID, err := strconv.ParseInt(chi.URLParam(r, "familyID"), 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid family id")
			return
		}

		detail, err := store.GetFamilyDetail(r.Context(), familyID)
		if err != nil {
			status := http.StatusInternalServerError
			if err == data.ErrNotFound {
				status = http.StatusNotFound
			}
			writeError(w, status, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, detail)
	}
}

func handleMemberAssignments(store data.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		memberID, err := strconv.ParseInt(chi.URLParam(r, "memberID"), 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid member id")
			return
		}

		assignments, err := store.GetMemberAssignments(r.Context(), memberID)
		if err != nil {
			status := http.StatusInternalServerError
			if err == data.ErrNotFound {
				status = http.StatusNotFound
			}
			writeError(w, status, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, assignments)
	}
}
