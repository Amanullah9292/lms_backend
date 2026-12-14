# M1 — Identity

_Status: **Built** (mock password hasher; real bcrypt scheduled, see below)._

## Goal

Any person can create an account with email, log in, and keep a profile
with personal and education data. Applicants and staff share the same
account type; what they can do comes from roles (see M2).

## In scope

- Sign up with email + password.
- Log in with email + password.
- View / update own profile.
- Add / update / remove own qualifications (FSC or equivalent).

## Out of scope (for now)

- Email / identity verification.
- Password reset.
- Social login.

## Auth — Decided

- Real password hashing and real tokens. Storage in memory (no DB yet);
  restart clears users and sessions.
- **Passwords:** bcrypt (`golang.org/x/crypto/bcrypt`), cost 12.
  Password length 8–72 bytes; longer is rejected with a clear error
  (bcrypt ignores bytes past 72).
- **Tokens:** JWT via `github.com/golang-jwt/jwt/v5`.
  - Signing: HS256, secret from env `JWT_SECRET` (in `.env`).
  - Lifetime: 1 hour. No refresh token for now.
  - Claims: `sub` (user id), `iat`, `exp`, `jti`. No roles in the token;
    permissions are looked up per request.
  - Client sends `Authorization: Bearer <token>`.
- **Logout:** token `jti` added to an in-memory blocklist until `exp`.

## Entities (draft)

- **User** — id, email (unique, case-insensitive), password credential,
  status (active / disabled), created_at.
- **Profile** — user_id, full name, father name, CNIC/ID no., date of
  birth, gender, phone, address.
- **Qualification** — user_id, type (from fixed list below),
  board/institution, passing year, obtained marks, total marks,
  percentage (derived).

## Decided

- **Sign up** needs only email, password, full name.
- **Before applying** the profile must be complete: CNIC, date of birth,
  phone, address, plus one matric-level and one intermediate-level
  qualification. Apply checks this.
- **Qualification types:** fixed list in code for now. Later the Catalog
  Manager may manage it via API.

  | Type | Level |
  |---|---|
  | Matric | matric |
  | O-Level | matric |
  | FSC | intermediate |
  | ICS | intermediate |
  | ICom | intermediate |
  | FA | intermediate |
  | A-Level | intermediate |
  | DAE | intermediate |

- **Editing after applying:** user may edit profile and qualifications
  any time. Each application keeps a snapshot taken at submit; edits do
  not change it. Merit always uses the snapshot.
- **Two intermediate-level qualifications:** the user picks which one
  to apply with. Same for matric level.

## Rules

- Email unique across all users.
- Percentage = obtained / total × 100; total > 0; obtained ≤ total.
- A user may hold many qualifications; admissions read the
  intermediate-level one (FSC or equivalent) and the matric-level one.

## Draft API

| Method | Route | Purpose |
|---|---|---|
| POST | /auth/signup | Create account |
| POST | /auth/login | Log in, return JWT |
| POST | /auth/logout | Block current token (`jti`) |
| GET | /me | Own account + profile |
| PATCH | /me/profile | Update own profile |
| GET | /me/qualifications | List own qualifications |
| POST | /me/qualifications | Add qualification |
| PUT | /me/qualifications/{id} | Replace qualification (all fields) |
| DELETE | /me/qualifications/{id} | Remove qualification |

## Responses & errors — Decided

- Signup with an existing email → `409 EMAIL_TAKEN`.
- Login success → JSON body `{ "accessToken": "...", "expiresAt": "..." }`
  (no cookie).
- Login failure → always `401 INVALID_CREDENTIALS` (unknown email or
  wrong password). Unknown email still runs a bcrypt check against a
  dummy hash, so timing does not reveal whether the email exists.
- Missing / invalid / expired / blocked token → `401 UNAUTHENTICATED`.
- Passwords, tokens and secrets are never logged.

## Design — Decided

### Layout

```
internal/platform/security/      shared: bcrypt hasher, JWT issue/verify
internal/platform/authctx/       put/get user ID in request context
internal/modules/identity/
  domain/          User, Profile, Qualification, errors, validation
  application/     ports.go, auth_service.go, profile_service.go
  adapters/memory/ in-memory users, qualifications, token blocklist
  adapters/http/   handlers + auth middleware
api/domains/identity/openapi.yaml + oapi-codegen.yaml
```

- New module `identity` (users are not only students). The empty
  `student` module skeleton is left untouched.
- `authctx` is separate so other modules can read the current user
  without importing `identity`.
- Clock injected as `now func() time.Time` for tests.

### Outbound ports (implemented by adapters)

```go
type UserRepository interface {
    Create(ctx, user, profile) error                        // ErrEmailTaken
    GetByEmail(ctx, email) (User, error)                    // ErrUserNotFound
    GetByID(ctx, id) (User, Profile, error)
    UpdateProfile(ctx, id, ProfileUpdate, at) (Profile, error)
}

type QualificationRepository interface {
    List(ctx, userID) ([]Qualification, error)
    Add(ctx, q) error
    Update(ctx, q) error            // must belong to q.UserID
    Delete(ctx, userID, id) error
}

type PasswordHasher interface {
    Hash(ctx, password) (string, error)
    Verify(ctx, password, hash) (bool, error)
}

type TokenIssuer   interface { Issue(ctx, userID) (IssuedToken, error) }
type TokenVerifier interface { Verify(ctx, raw) (TokenClaims, error) }   // alg, signature, exp
type TokenBlocklist interface {
    Block(ctx, tokenID, until) error
    IsBlocked(ctx, tokenID) (bool, error)
}
```

### Inbound use cases (called by HTTP)

```go
type AuthUseCases interface {
    SignUp(ctx, SignUpInput) (User, error)          // email, password, fullName
    Login(ctx, email, password) (Session, error)    // token, expiresAt, userID
    Logout(ctx, rawToken) error
    Authenticate(ctx, rawToken) (UserID, error)     // used by middleware
}

type ProfileUseCases interface {
    GetMe(ctx, id) (Me, error)   // user + profile + qualifications + profileComplete
    UpdateProfile(ctx, id, ProfileUpdate) (Profile, error)
    ListQualifications(ctx, id) ([]Qualification, error)
    AddQualification(ctx, id, QualificationInput) (Qualification, error)
    UpdateQualification(ctx, id, qid, QualificationInput) (Qualification, error)
    DeleteQualification(ctx, id, qid) error
}
```

Two services: `AuthService` and `ProfileService`.

### Middleware

Reads `Authorization: Bearer <token>` → verify → check blocklist → put
user ID in context. Failure → `401 UNAUTHENTICATED`.

### Startup

`JWT_SECRET` must be set and at least 32 bytes, or the server refuses to
start.

## Known gaps (fixed in M2 — Access)

- Campus module has its own admin login (`CampusAdministrator.AdminID` +
  password). Under the new plan admins are normal users with roles; to
  be merged in M2.
- Campus admin password rule (12–128 characters) differs from M1
  (8–72 bytes); aligned in M2.

## Build steps (all built)

1. `internal/platform/security`: bcrypt hasher + JWT service, with tests.
2. `identity/domain`: types, validation, errors, with tests.
3. `identity/adapters/memory`: repositories + blocklist, with tests.
4. `identity/application`: AuthService + ProfileService, with tests.
5. OpenAPI spec + codegen + HTTP handlers + middleware.
6. Wiring in `cmd/api/main.go` + config (`JWT_SECRET`).

## Current state — mock hasher (built)

The build used a **mock password hasher** to move fast. The bcrypt code
exists and is tested but is **not wired**.

- `identity/adapters/mock/hasher.go`: `"mock-sha256$" + hex(sha256)`,
  constant-time compare. No salt, no cost. **Not safe for real users.**
- `internal/platform/security/bcrypt.go`: real hasher (cost 12), unused.
- Campus module has its own mock hasher too
  (`campus/adapters/mock/password_hasher.go`).
- `MOCK_AUTH=true` seeds fixed logins (`super@`, `campusadmin@`, `user@`,
  `student@lms.local`) and campus PBK001, and logs `[MOCK] login ok`.
  Without it the same mock stack starts with no seed.
- JWT is real (HS256, `JWT_SECRET`, 1h). Storage is in memory.

## Scheduled — switch to real bcrypt (before any real user or DB)

Must be done before the PostgreSQL step or any deployment with real
people. Each item needs approval.

1. Small adapter: `security.BcryptHasher` → identity `PasswordHasher`
   port (and campus port until M2 merges campus admins into users).
2. `cmd/api/main.go`: use bcrypt when `MOCK_AUTH` is not `true`; keep the
   mock hasher only for mock mode (fast tests and seed).
3. Seed passwords re-hashed with bcrypt at start, or seeding allowed only
   in mock mode (decide then).
4. Tests: login, sign-up and the dummy-hash timing check with bcrypt
   (low cost in tests).
5. Remove the duplicate `PasswordHasher` interface in `internal/bootstrap`
   (use one shared port).
6. Check: no mock hash format (`mock-sha256$`) left in stored data.

## Open questions

- Forgot password: how is a user helped to reset it (admin assist or
  self-service)?
