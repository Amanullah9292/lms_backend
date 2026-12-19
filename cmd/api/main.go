package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	identitypostgres "github.com/mac/fuuast_lms/internal/modules/identity/adapters/postgres"
	identitytoken "github.com/mac/fuuast_lms/internal/modules/identity/adapters/token"
	identityapp "github.com/mac/fuuast_lms/internal/modules/identity/application"
	"github.com/mac/fuuast_lms/internal/modules/identity/domain"
	"github.com/mac/fuuast_lms/internal/platform/authctx"
	"github.com/mac/fuuast_lms/internal/platform/httpx"
	"github.com/mac/fuuast_lms/internal/platform/security"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	ctx := context.Background()

	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	pool, err := identitypostgres.OpenPool(ctx, identitypostgres.DBConfig{
		Host:     envOr("DB_HOST", "localhost"),
		Port:     envOr("DB_PORT", "5432"),
		Username: envOr("DB_USER", "university_app"),
		Password: os.Getenv("DB_PASSWORD"),
		Name:     envOr("DB_NAME", "fuuast_lms"),
		SSLMode:  envOr("DB_SSLMODE", "disable"),
	})
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	identityStore := identitypostgres.NewStore(pool)

	jwtService, err := security.NewJWTService(cfg.JWTSecret, tokenTTL, nil)
	if err != nil {
		log.Fatalf("jwt: %v", err)
	}
	tokens := identitytoken.NewJWT(jwtService)

	bcryptHasher, err := security.NewBcryptHasher(security.DefaultBcryptCost)
	if err != nil {
		log.Fatalf("bcrypt: %v", err)
	}

	authService, err := identityapp.NewAuthService(
		ctx,
		identityStore,
		bcryptHasher,
		tokens,
		tokens,
		identityStore,
		nil,
		nil,
	)
	if err != nil {
		log.Fatalf("auth service: %v", err)
	}

	authenticator := NewAuthenticator(authService, identityStore)

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(httpx.LimitJSONBody)
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	})

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, HealthResponse{Status: "ok"})
	})

	router.Get("/university", func(w http.ResponseWriter, r *http.Request) {
		var name string
		if err := pool.QueryRow(r.Context(), `SELECT name FROM university WHERE singleton = true`).Scan(&name); err != nil || strings.TrimSpace(name) == "" {
			name = cfg.UniversityName
		}
		writeJSON(w, http.StatusOK, map[string]string{"name": name})
	})

	router.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write([]byte(swaggerHTML))
	})

	router.Post("/api/v1/auth/signup", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email    string `json:"email"`
			FullName string `json:"fullName"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, httpx.CodeBadRequest, "invalid JSON body", nil)
			return
		}
		acc, err := authService.SignUp(r.Context(), identityapp.SignUpInput{
			Email:    req.Email,
			FullName: req.FullName,
			Password: req.Password,
		})
		if err != nil {
			switch {
			case errors.Is(err, domain.ErrEmailTaken):
				httpx.WriteError(w, http.StatusConflict, "EMAIL_TAKEN", "email already in use", nil)
			default:
				var ve *domain.ValidationError
				if errors.As(err, &ve) {
					httpx.WriteError(w, http.StatusBadRequest, httpx.CodeBadRequest, "validation failed", ve.Fields)
					return
				}
				httpx.WriteInternalError(w)
			}
			return
		}
		writeJSON(w, http.StatusCreated, acc)
	})

	router.Post("/api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.WriteError(w, http.StatusBadRequest, httpx.CodeBadRequest, "invalid JSON body", nil)
			return
		}
		sess, err := authService.Login(r.Context(), req.Email, req.Password)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidCredentials) {
				httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthenticated, "invalid credentials", nil)
				return
			}
			httpx.WriteInternalError(w)
			return
		}
		writeJSON(w, http.StatusOK, sess)
	})

	router.With(authenticator.RequireAuth).Post("/api/v1/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := authctx.TokenFrom(r.Context())
		if err := authService.Logout(r.Context(), raw); err != nil {
			httpx.WriteInternalError(w)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	router.With(authenticator.RequireAuth).Get("/api/v1/me", func(w http.ResponseWriter, r *http.Request) {
		principal, ok := authctx.PrincipalFrom(r.Context())
		if !ok || strings.TrimSpace(principal.UserID) == "" {
			writeUnauthorized(w)
			return
		}
		user, err := identityStore.GetByID(r.Context(), domain.UserID(principal.UserID))
		if err != nil {
			if errors.Is(err, domain.ErrUserNotFound) {
				writeUnauthorized(w)
				return
			}
			httpx.WriteInternalError(w)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id":       user.ID,
			"email":    user.Email,
			"fullName": user.FullName,
			"status":   user.Status,
			"phone":    user.Phone,
			"address":  user.Address,
		})
	})

	router.With(authenticator.RequireAuth).Delete("/api/v1/me", func(w http.ResponseWriter, r *http.Request) {
		principal, ok := authctx.PrincipalFrom(r.Context())
		if !ok || strings.TrimSpace(principal.UserID) == "" {
			writeUnauthorized(w)
			return
		}
		if err := identityStore.DeleteUser(r.Context(), domain.UserID(principal.UserID)); err != nil {
			if errors.Is(err, domain.ErrUserNotFound) {
				http.NotFound(w, r)
				return
			}
			httpx.WriteInternalError(w)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	router.Get("/openapi.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(openAPIJSON))
	})

	router.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write([]byte(swaggerHTML))
	})

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("University LMS API listening on :8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

const swaggerHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>University LMS API</title>
    <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function () {
            window.ui = SwaggerUIBundle({
                url: "/openapi.json",
                dom_id: "#swagger-ui",
                presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
                layout: "StandaloneLayout"
            });
        };
    </script>
</body>
</html>`

const openAPIJSON = `{
  "openapi": "3.0.3",
  "info": {
    "title": "University LMS API",
    "version": "1.0.0"
  },
  "components": {
    "securitySchemes": {
      "bearerAuth": {
        "type": "http",
        "scheme": "bearer",
        "bearerFormat": "JWT"
      }
    }
  },
  "paths": {
    "/health": {
      "get": {
        "summary": "Health check",
        "responses": {
          "200": { "description": "OK" }
        }
      }
    },
    "/university": {
      "get": {
        "summary": "Get university name",
        "responses": {
          "200": { "description": "OK" }
        }
      }
    },
    "/api/v1/auth/signup": {
      "post": {
        "summary": "Sign up",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": ["email", "fullName", "password"],
                "properties": {
                  "email": { "type": "string", "format": "email" },
                  "fullName": { "type": "string" },
                  "password": { "type": "string" }
                }
              }
            }
          }
        },
        "responses": {
          "201": { "description": "Created" },
          "400": { "description": "Validation failed" },
          "409": { "description": "Email already in use" }
        }
      }
    },
    "/api/v1/auth/login": {
      "post": {
        "summary": "Log in",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "required": ["email", "password"],
                "properties": {
                  "email": { "type": "string", "format": "email" },
                  "password": { "type": "string" }
                }
              }
            }
          }
        },
        "responses": {
          "200": { "description": "OK" },
          "401": { "description": "Invalid credentials" }
        }
      }
    },
    "/api/v1/auth/logout": {
      "post": {
        "summary": "Log out",
        "security": [{ "bearerAuth": [] }],
        "responses": {
          "204": { "description": "No Content" },
          "401": { "description": "Unauthorized" }
        }
      }
    },
    "/api/v1/me": {
      "get": {
        "summary": "Get current user",
        "security": [{ "bearerAuth": [] }],
        "responses": {
          "200": { "description": "OK" },
          "401": { "description": "Unauthorized" }
        }
      },
      "delete": {
        "summary": "Delete current user",
        "security": [{ "bearerAuth": [] }],
        "responses": {
          "204": { "description": "No Content" },
          "401": { "description": "Unauthorized" },
          "404": { "description": "Not found" }
        }
      }
    }
  }
}`
