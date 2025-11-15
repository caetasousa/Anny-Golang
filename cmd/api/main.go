package main

import (
	//"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

type product struct {
	ID   string
	Name string
}

func main() {
	r := chi.NewRouter()
	r.Use(myMiddleware)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		println("Endpoint dad app")
		w.Write([]byte("Hello, World!"))
	})

	r.Get("/json", func(w http.ResponseWriter, r *http.Request) {
		//w.Header().Set("Content-Type", "application/json")
		obj := map[string]string{"message": "OIii, JSON!"}
		// objJson, _ := json.Marshal(obj)
		// w.Write(objJson)
		render.JSON(w, r, obj)
	})
	r.Post("/product", func(w http.ResponseWriter, r *http.Request) {
		var product product
		render.DecodeJSON(r.Body, &product)
		product.ID = "12345"
		render.JSON(w, r, product)
	})

	http.ListenAndServe(":3000", r)
}

func myMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		println("before")
		next.ServeHTTP(w, r)
		println("after")
	})
}
