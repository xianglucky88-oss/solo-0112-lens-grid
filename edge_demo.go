package main

import "net/http"

func edgeDemoInput(trial string) Input {
	switch trial {
	case "zero":
		return edgeAcceptanceInput(0, false)
	case "mandatory":
		return edgeAcceptanceInput(1, true)
	default:
		return edgeAcceptanceInput(1, false)
	}
}

func edgeDemoHandler(w http.ResponseWriter, r *http.Request) {
	if method(w, r, "GET") {
		respond(w, 200, edgeDemoInput(r.URL.Query().Get("trial")))
	}
}
