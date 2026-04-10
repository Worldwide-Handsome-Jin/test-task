package docs

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Handler serves a minimal Swagger UI + the OpenAPI spec.
type Handler struct{}

// NewHandler constructs a docs Handler.
func NewHandler() *Handler { return &Handler{} }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/swagger")

	switch path {
	case "/openapi.json", "/openapi.json/":
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(openAPISpec())
	default:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(swaggerUI))
	}
}

const swaggerUI = `<!DOCTYPE html>
<html>
<head>
  <title>Task Service API</title>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" >
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"> </script>
<script>
window.onload = function() {
  SwaggerUIBundle({
    url: "/swagger/openapi.json",
    dom_id: '#swagger-ui',
    presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
    layout: "BaseLayout"
  })
}
</script>
</body>
</html>`

func openAPISpec() map[string]any {
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":   "Task Service API",
			"version": "1.0.0",
		},
		"paths": map[string]any{
			"/api/v1/tasks": map[string]any{
				"get": map[string]any{
					"summary": "List tasks",
					"tags":    []string{"tasks"},
					"parameters": []map[string]any{
						{
							"name": "status", "in": "query", "required": false,
							"schema": map[string]any{"type": "string", "enum": []string{"new", "in_work", "done", "cancelled"}},
						},
					},
					"responses": map[string]any{"200": map[string]any{"description": "OK"}},
				},
				"post": map[string]any{
					"summary": "Create task",
					"tags":    []string{"tasks"},
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{"$ref": "#/components/schemas/CreateTaskRequest"},
							},
						},
					},
					"responses": map[string]any{"201": map[string]any{"description": "Created"}},
				},
			},
			"/api/v1/tasks/{id}": map[string]any{
				"get": map[string]any{
					"summary":    "Get task by ID",
					"tags":       []string{"tasks"},
					"parameters": []map[string]any{{"name": "id", "in": "path", "required": true, "schema": map[string]any{"type": "integer"}}},
					"responses":  map[string]any{"200": map[string]any{"description": "OK"}},
				},
				"put": map[string]any{
					"summary":    "Update task",
					"tags":       []string{"tasks"},
					"parameters": []map[string]any{{"name": "id", "in": "path", "required": true, "schema": map[string]any{"type": "integer"}}},
					"requestBody": map[string]any{
						"required": true,
						"content": map[string]any{
							"application/json": map[string]any{
								"schema": map[string]any{"$ref": "#/components/schemas/UpdateTaskRequest"},
							},
						},
					},
					"responses": map[string]any{"200": map[string]any{"description": "OK"}},
				},
				"delete": map[string]any{
					"summary":    "Delete task",
					"tags":       []string{"tasks"},
					"parameters": []map[string]any{{"name": "id", "in": "path", "required": true, "schema": map[string]any{"type": "integer"}}},
					"responses":  map[string]any{"204": map[string]any{"description": "No Content"}},
				},
			},
		},
		"components": map[string]any{
			"schemas": map[string]any{
				"Recurrence": map[string]any{
					"type":        "object",
					"description": "Recurrence configuration. Only fields relevant to `type` are required.",
					"properties": map[string]any{
						"type": map[string]any{
							"type": "string",
							"enum": []string{"daily", "monthly", "specific_dates", "even_odd"},
							"description": `
- daily: repeat every interval_days days
- monthly: repeat on a specific month_day (1-30) each month
- specific_dates: repeat only on the listed dates (YYYY-MM-DD)
- even_odd: repeat on even or odd days of the month`,
						},
						"interval_days": map[string]any{"type": "integer", "minimum": 1, "description": "Used with type=daily"},
						"month_day":     map[string]any{"type": "integer", "minimum": 1, "maximum": 30, "description": "Used with type=monthly"},
						"dates": map[string]any{
							"type":  "array",
							"items": map[string]any{"type": "string", "format": "date"},
							"description": "Used with type=specific_dates",
						},
						"parity": map[string]any{
							"type":        "string",
							"enum":        []string{"even", "odd"},
							"description": "Used with type=even_odd",
						},
					},
					"required": []string{"type"},
				},
				"CreateTaskRequest": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"title":        map[string]any{"type": "string"},
						"description":  map[string]any{"type": "string"},
						"status":       map[string]any{"type": "string", "enum": []string{"new", "in_work", "done", "cancelled"}},
						"scheduled_at": map[string]any{"type": "string", "format": "date-time"},
						"recurrence":   map[string]any{"$ref": "#/components/schemas/Recurrence"},
					},
					"required": []string{"title", "status"},
				},
				"UpdateTaskRequest": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"title":              map[string]any{"type": "string"},
						"description":        map[string]any{"type": "string"},
						"status":             map[string]any{"type": "string", "enum": []string{"new", "in_work", "done", "cancelled"}},
						"scheduled_at":       map[string]any{"type": "string", "format": "date-time"},
						"clear_scheduled_at": map[string]any{"type": "boolean", "description": "Set true to remove scheduled_at"},
						"recurrence":         map[string]any{"$ref": "#/components/schemas/Recurrence"},
						"clear_recurrence":   map[string]any{"type": "boolean", "description": "Set true to remove recurrence config"},
					},
				},
			},
		},
	}
}
