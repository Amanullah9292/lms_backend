package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	campushttp "github.com/mac/fuuast_lms/internal/modules/campus/adapters/http"
	campusapi "github.com/mac/fuuast_lms/internal/modules/campus/adapters/http/generated"
	campusmock "github.com/mac/fuuast_lms/internal/modules/campus/adapters/mock"
	campusapp "github.com/mac/fuuast_lms/internal/modules/campus/application"

	identityhttp "github.com/mac/fuuast_lms/internal/modules/identity/adapters/http"
	identityapi "github.com/mac/fuuast_lms/internal/modules/identity/adapters/http/generated"
	identitymemory "github.com/mac/fuuast_lms/internal/modules/identity/adapters/memory"
	identitymock "github.com/mac/fuuast_lms/internal/modules/identity/adapters/mock"
	identitytoken "github.com/mac/fuuast_lms/internal/modules/identity/adapters/token"
	identityapp "github.com/mac/fuuast_lms/internal/modules/identity/application"

	"github.com/mac/fuuast_lms/internal/platform/httpx"
	"github.com/mac/fuuast_lms/internal/platform/security"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func main() {
	ctx := context.Background()

	// 1. Configuration. Never log the secret.
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// 2. Identity: in-memory storage, mock hasher, real JWT.
	jwtService, err := security.NewJWTService(cfg.JWTSecret, tokenTTL, nil)
	if err != nil {
		log.Fatalf("jwt: %v", err)
	}

	tokens := identitytoken.NewJWT(jwtService)

	users := identitymemory.NewUserRepository()

	authService, err := identityapp.NewAuthService(
		ctx,
		users,
		identitymock.NewPasswordHasher(),
		tokens,
		tokens,
		identitymemory.NewTokenBlocklist(nil),
		nil,
		nil,
	)
	if err != nil {
		log.Fatalf("auth service: %v", err)
	}

	profileService := identityapp.NewProfileService(
		users,
		identitymemory.NewQualificationRepository(),
		nil,
		nil,
	)

	// User types are a mock until M2 roles. Unknown users are TypeUser.
	userTypes := identitymock.NewUserTypes()

	// One authenticator for every module's guard.
	authenticator := identitymock.NewPrincipalResolver(authService, userTypes)

	// 3. Campus: mock storage and hasher.
	campusService := campusapp.NewService(
		campusmock.NewRepository(),
		campusmock.NewPasswordHasher(),
	)

	// 4. Mock mode: seeded logins, the PBK001 campus and the login log.
	var handlerAuth identityapp.AuthUseCases = authService

	if cfg.MockAuth {
		if err := identitymock.Seed(ctx, authService, userTypes); err != nil {
			log.Fatalf("seed identity: %v", err)
		}

		if err := campusmock.SeedCampuses(ctx, campusService); err != nil {
			log.Fatalf("seed campuses: %v", err)
		}

		handlerAuth = identitymock.NewLoggingAuth(authService, userTypes, nil)
	}

	// 5. Router.
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	addr := ":8080"
	if os.Getenv("AUTH_DISABLED") == "true" {
		if !cfg.MockAuth {
			log.Fatal("AUTH_DISABLED needs MOCK_AUTH=true")
		}
		addr = "127.0.0.1:8080" // this machine only
		router.Use(noAuth(router))
		log.Println("WARNING: AUTH_DISABLED, every request without a token is Super Admin")
	}

	router.Get("/admin", adminPage)

	// 6. Health endpoint.
	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(HealthResponse{
			Status: "ok",
		}); err != nil {
			log.Printf("Health response error: %v", err)
		}
	})

	// 7. OpenAPI specifications.
	router.Get("/openapi/campus.json", func(w http.ResponseWriter, r *http.Request) {
		spec, err := campusapi.GetSwagger()
		if err != nil {
			http.Error(
				w,
				"Unable to load Campus OpenAPI specification",
				http.StatusInternalServerError,
			)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(spec); err != nil {
			log.Printf("Campus OpenAPI response error: %v", err)
		}
	})

	router.Get("/openapi/identity.json", func(w http.ResponseWriter, r *http.Request) {
		spec, err := identityapi.GetSwagger()
		if err != nil {
			http.Error(
				w,
				"Unable to load Identity OpenAPI specification",
				http.StatusInternalServerError,
			)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(spec); err != nil {
			log.Printf("Identity OpenAPI response error: %v", err)
		}
	})

	// 8. Swagger UI.
	router.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")

		if _, err := w.Write([]byte(swaggerHTML)); err != nil {
			log.Printf("Swagger UI response error: %v", err)
		}
	})

	// 9. Campus module routes.
	// Middleware order:
	// Guard -> Body limit -> OpenAPI validator -> Strict handler.

	campusValidator, campusGuard := specMiddlewares(
		"campus",
		campusapi.GetSwagger,
		authenticator,
	)

	campusapi.HandlerWithOptions(
		campusapi.NewStrictHandlerWithOptions(
			campushttp.NewHandler(campusService),
			nil,
			campusapi.StrictHTTPServerOptions{
				RequestErrorHandlerFunc:  httpx.RequestErrorHandler,
				ResponseErrorHandlerFunc: httpx.ResponseErrorHandler,
			},
		),
		campusapi.ChiServerOptions{
			BaseRouter: router,
			Middlewares: []campusapi.MiddlewareFunc{
				campusValidator,
				httpx.LimitJSONBody,
				campusGuard,
			},
			ErrorHandlerFunc: httpx.ParamErrorHandler,
		},
	)

	// 10. Identity module routes.

	identityValidator, identityGuard := specMiddlewares(
		"identity",
		identityapi.GetSwagger,
		authenticator,
	)

	identityapi.HandlerWithOptions(
		identityapi.NewStrictHandlerWithOptions(
			identityhttp.NewHandler(handlerAuth, profileService),
			nil,
			identityapi.StrictHTTPServerOptions{
				RequestErrorHandlerFunc:  httpx.RequestErrorHandler,
				ResponseErrorHandlerFunc: httpx.ResponseErrorHandler,
			},
		),
		identityapi.ChiServerOptions{
			BaseRouter: router,
			Middlewares: []identityapi.MiddlewareFunc{
				identityValidator,
				httpx.LimitJSONBody,
				identityGuard,
			},
			ErrorHandlerFunc: httpx.ParamErrorHandler,
		},
	)

	// 11. Start HTTP server.
	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("University LMS API starting")

	if cfg.MockAuth {
		log.Println("MOCK_AUTH=true: seeded mock logins and campus PBK001")
	}

	log.Println("Campus module: MOCK storage")
	log.Println("Registered: GET, POST /api/v1/campuses")
	log.Println("Registered: GET, PATCH, DELETE /api/v1/campuses/{campusCode}")
	log.Println("Registered: POST /api/v1/campuses/{campusCode}/activate")

	log.Println("Identity module: in-memory storage, mock hasher, JWT")
	log.Println("Registered: POST /api/v1/auth/signup, /api/v1/auth/login, /api/v1/auth/logout")
	log.Println("Registered: GET /api/v1/me, PATCH /api/v1/me/profile")
	log.Println("Registered: GET, POST /api/v1/me/qualifications")
	log.Println("Registered: PUT, DELETE /api/v1/me/qualifications/{qualificationId}")

	log.Println("Swagger UI: http://localhost:8080/swagger")
	log.Println("Campus OpenAPI: /openapi/campus.json")
	log.Println("Identity OpenAPI: /openapi/identity.json")

	log.Println("Listening on :8080")

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

// specMiddlewares builds a module's request validator and auth guard
// from its embedded spec. Each gets its own spec copy, because the
// validator changes the one it is given.
func specMiddlewares(
	module string,
	loadSpec func() (*openapi3.T, error),
	authenticator httpx.Authenticator,
) (validator, guard func(http.Handler) http.Handler) {

	validatorSpec, err := loadSpec()
	if err != nil {
		log.Fatalf("load %s spec: %v", module, err)
	}

	guardSpec, err := loadSpec()
	if err != nil {
		log.Fatalf("load %s spec: %v", module, err)
	}

	validator, err = httpx.RequestValidator(validatorSpec)
	if err != nil {
		log.Fatalf("%s request validator: %v", module, err)
	}

	guard, err = httpx.Guard(guardSpec, authenticator)
	if err != nil {
		log.Fatalf("%s guard: %v", module, err)
	}

	return validator, guard
}

const swaggerHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">

    <title>University LMS API Documentation</title>

    <link
        rel="stylesheet"
        href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"
    />

    <style>
        body {
            margin: 0;
            background: #fafafa;
        }

        .swagger-ui .topbar {
            background-color: #172554;
        }
    </style>
</head>

<body>

    <div id="swagger-ui"></div>

    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>

    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-standalone-preset.js"></script>

    <script>
        window.onload = function () {

            window.ui = SwaggerUIBundle({

                urls: [
                    {
                        name: "Campus API",
                        url: "/openapi/campus.json"
                    },
                    {
                        name: "Identity API",
                        url: "/openapi/identity.json"
                    }
                ],

                "urls.primaryName": "Campus API",

                dom_id: "#swagger-ui",

                deepLinking: true,

                displayRequestDuration: true,

                filter: true,

                persistAuthorization: true,

                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],

                layout: "StandaloneLayout",

                validatorUrl: null
            });

        };
    </script>

</body>
</html>`
