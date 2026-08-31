package controllers

import (
	"io"
	"net/http"
	"os"
)

// ServeOpenAPISpec serves the openapi.yaml file.
func ServeOpenAPISpec(w http.ResponseWriter, r *http.Request) {
	f, err := os.Open("openapi.yaml")
	if err != nil {
		http.Error(w, "openapi spec not found", http.StatusNotFound)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/x-yaml")
	_, _ = io.Copy(w, f)
}

// ServeSwaggerUI serves a minimal HTML page that loads Swagger UI from CDN
// and points it at /openapi.yaml.
func ServeSwaggerUI(w http.ResponseWriter, r *http.Request) {
	html := `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>CollabDocs API Docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@4.15.5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = function() {
      const ui = SwaggerUIBundle({
        url: '/openapi.yaml',
        dom_id: '#swagger-ui',
        presets: [SwaggerUIBundle.presets.apis],
        layout: 'BaseLayout'
      })
      window.ui = ui
    }
  </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}
