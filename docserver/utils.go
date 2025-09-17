package main

import (
	"encoding/json"
	"net/http"
)

func MakeHandler(handler func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		err := handler(w, r)
		if err != nil {
			response := map[string]string{
				"error": err.Error(),
			}
			WriteResponse(w, http.StatusInternalServerError, response)
		}
	}
}

func WriteResponse(w http.ResponseWriter, status int, response any) {

	json, err := json.Marshal(response)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(json)

}
