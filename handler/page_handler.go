package handler

import "net/http"

func AuthPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "templates/index2.html")
}
