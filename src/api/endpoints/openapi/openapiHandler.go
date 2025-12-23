package openapi

import (
	"fmt"
	"github.com/MarceloPetrucio/go-scalar-api-reference"
	"log/slog"
	"net/http"
	"github.com/pkg/browser"
)

func AddOpenApi(mux *http.ServeMux) error {
	mux.HandleFunc("GET /openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-yaml")
		http.ServeFile(w, r, "./openapi/openapi.yaml")
	})

	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		htmlContent, err := scalar.ApiReferenceHTML(&scalar.Options{
			SpecURL: "http://localhost:8080/openapi.yaml", // Full URL
			CustomOptions: scalar.CustomOptions{
				PageTitle: "Hinge-But-Better",
			},
			DarkMode: true,
		})

		if err != nil {
			slog.Error("error setting up openapi", "error", err)
			return
		}
		w.Header().Set("Content-Type", "text/html")

		_, err2 := fmt.Fprint(w, htmlContent)
		if err2 != nil {
			slog.Error(err2.Error())
			return
		}
	})

	err := browser.OpenURL("http://localhost:8080/docs")
	if err != nil {
		return err
	}

	return nil
}
