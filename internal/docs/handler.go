package docs

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed openapi.yaml
var openapiSpec []byte

const scalarHTML = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Mining OMS API Reference</title>
  </head>
  <body>
    <div id="app"></div>
    <script type="module">
      import { createApiReference } from 'https://cdn.jsdelivr.net/npm/@scalar/api-reference/esm.js'

      createApiReference('#app', {
        url: '/openapi.yaml',
        theme: 'default',
        layout: 'modern',
      })
    </script>
  </body>
</html>
`

// RegisterRoutes mounts the OpenAPI specification and Scalar API Reference UI routes.
func RegisterRoutes(r gin.IRoutes) {
	r.GET("/openapi.yaml", getOpenAPISpec)
	r.GET("/docs", getScalarDocs)
}

func getOpenAPISpec(c *gin.Context) {
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, "application/yaml; charset=utf-8", openapiSpec)
}

func getScalarDocs(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(scalarHTML))
}
