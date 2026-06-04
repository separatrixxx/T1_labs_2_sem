package main

import (
	"net/http"
)

const openAPISpec = `{
  "openapi": "3.0.0",
  "info": {
    "title": "Demo App 1 API",
    "version": "1.0.0",
    "description": "REST API для управления пользователями и заказами"
  },
  "servers": [{ "url": "http://localhost:8081" }],
  "paths": {
    "/api/users": {
      "get": {
        "summary": "Список пользователей",
        "tags": ["Users"],
        "responses": {
          "200": { "description": "OK", "content": { "application/json": { "schema": { "type": "array", "items": { "$ref": "#/components/schemas/User" } } } } }
        }
      },
      "post": {
        "summary": "Создать пользователя",
        "tags": ["Users"],
        "requestBody": {
          "required": true,
          "content": { "application/json": { "schema": { "$ref": "#/components/schemas/UserInput" } } }
        },
        "responses": {
          "200": { "description": "Created", "content": { "application/json": { "schema": { "$ref": "#/components/schemas/User" } } } }
        }
      }
    },
    "/api/users/{id}": {
      "get": {
        "summary": "Получить пользователя",
        "tags": ["Users"],
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "integer" } }],
        "responses": {
          "200": { "description": "OK", "content": { "application/json": { "schema": { "$ref": "#/components/schemas/User" } } } },
          "404": { "description": "Not found" }
        }
      },
      "put": {
        "summary": "Обновить пользователя",
        "tags": ["Users"],
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "integer" } }],
        "requestBody": {
          "required": true,
          "content": { "application/json": { "schema": { "$ref": "#/components/schemas/UserInput" } } }
        },
        "responses": { "204": { "description": "Updated" } }
      },
      "delete": {
        "summary": "Удалить пользователя",
        "tags": ["Users"],
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "integer" } }],
        "responses": { "204": { "description": "Deleted" } }
      }
    },
    "/api/orders": {
      "get": {
        "summary": "Список заказов",
        "tags": ["Orders"],
        "responses": {
          "200": { "description": "OK", "content": { "application/json": { "schema": { "type": "array", "items": { "$ref": "#/components/schemas/Order" } } } } }
        }
      },
      "post": {
        "summary": "Создать заказ",
        "tags": ["Orders"],
        "requestBody": {
          "required": true,
          "content": { "application/json": { "schema": { "$ref": "#/components/schemas/OrderInput" } } }
        },
        "responses": {
          "200": { "description": "Created", "content": { "application/json": { "schema": { "$ref": "#/components/schemas/Order" } } } }
        }
      }
    },
    "/api/orders/{id}": {
      "get": {
        "summary": "Получить заказ",
        "tags": ["Orders"],
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "integer" } }],
        "responses": {
          "200": { "description": "OK", "content": { "application/json": { "schema": { "$ref": "#/components/schemas/Order" } } } },
          "404": { "description": "Not found" }
        }
      },
      "put": {
        "summary": "Обновить заказ",
        "tags": ["Orders"],
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "integer" } }],
        "requestBody": {
          "required": true,
          "content": { "application/json": { "schema": { "$ref": "#/components/schemas/OrderInput" } } }
        },
        "responses": { "204": { "description": "Updated" } }
      },
      "delete": {
        "summary": "Удалить заказ",
        "tags": ["Orders"],
        "parameters": [{ "name": "id", "in": "path", "required": true, "schema": { "type": "integer" } }],
        "responses": { "204": { "description": "Deleted" } }
      }
    }
  },
  "components": {
    "schemas": {
      "User": {
        "type": "object",
        "properties": {
          "id":         { "type": "integer" },
          "name":       { "type": "string" },
          "email":      { "type": "string" },
          "created_at": { "type": "string", "format": "date-time" }
        }
      },
      "UserInput": {
        "type": "object",
        "required": ["name", "email"],
        "properties": {
          "name":  { "type": "string", "example": "Alice" },
          "email": { "type": "string", "example": "alice@example.com" }
        }
      },
      "Order": {
        "type": "object",
        "properties": {
          "id":          { "type": "integer" },
          "user_id":     { "type": "integer" },
          "amount":      { "type": "number" },
          "description": { "type": "string" },
          "created_at":  { "type": "string", "format": "date-time" }
        }
      },
      "OrderInput": {
        "type": "object",
        "required": ["user_id", "amount"],
        "properties": {
          "user_id":     { "type": "integer", "example": 1 },
          "amount":      { "type": "number",  "example": 99.99 },
          "description": { "type": "string",  "example": "Test order" }
        }
      }
    }
  }
}`

const swaggerHTML = `<!DOCTYPE html>
<html>
<head>
  <title>Demo App 1 — API Docs</title>
  <meta charset="utf-8"/>
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script>
  SwaggerUIBundle({
    url: "/api/openapi.json",
    dom_id: '#swagger-ui',
    presets: [SwaggerUIBundle.presets.apis, SwaggerUIBundle.SwaggerUIStandalonePreset],
    layout: "BaseLayout",
    deepLinking: true
  })
</script>
</body>
</html>`

func serveSwaggerUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(swaggerHTML))
}

func serveOpenAPISpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(openAPISpec))
}
