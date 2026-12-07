package main

import "net/http"

func nuevoRuteador() http.Handler {
	ruteador := http.NewServeMux()
	ruteador.HandleFunc("GET /api/salud", salud)
	return ruteador
}

func salud(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
