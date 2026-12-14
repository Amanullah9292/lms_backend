# M2 — Access (roles & permissions)

_Status: **Decided. Building** (M2-1, M2-2 built)._

## Goal

Many admins, each allowed only their own operations, at university or
campus level. Frontend shows only allowed screens.

## Model

- **Permission** — fixed string in code, e.g. `catalog.course.write`,
  `admissions.application.review`, `finance.application.accept`.
- **Role** — named bundle of permissions, e.g. *Admissions Admin*.
- **RoleAssignment** — user + role + scope.
  - scope = `university`, or `campus:{campus_id}`.
- Handlers/services check: *does user hold permission P in scope S?*

## Decided

- Roles are **fixed in code** for now: each role is a fixed bundle of
  permissions. Custom roles may come later without changing the model,
  because code checks permissions, not role names.
- **No limit** on how many people hold a role, except **Campus Admin:
  exactly one per campus**.
- Added role: **Timetable / Rooms Admin** (campus scope).
- One user **may hold several roles, in several campuses**.
- Every role assignment change is **audit-logged**: who did it, what
  (assign / remove), which role, which user, which scope, when.
- **Campus Admin is an existing user** given the role through
  `POST /campuses/{code}/admins`. Campus create no longer takes admin
  fields. A campus has **zero or one** Campus Admin.
- **Super Admin** is a normal identity user holding the `super_admin`
  role, created by bootstrap only. The role is never grantable or
  removable through the API.
- **Student** is an enrollment record (M6), not a role.
- **University scope covers every campus.**
- **Grant rule:** to assign (or remove) a role you need that role's
  *grant permission* in that scope. You do **not** need the role's other
  permissions. (Replaces the earlier "nobody can grant a permission they
  do not hold" rule, which blocked the Campus Manager from creating
  Campus Admins.)
- **Nobody assigns or removes their own roles.**
- Assign checks that the user exists (identity) and, for campus scope,
  that the campus exists. Access reaches identity and campus through
  small ports, never by importing them.
- **Route guard:** the OpenAPI `security` entry lists permission names.
  Inside one entry all are needed; across entries any one entry is
  enough (standard OpenAPI). The guard asks "held in some scope?"; the
  service then checks the exact scope. Permissions are looked up on
  every request (not stored in the JWT), so a removed role stops working
  at once.

## Roles

**University scope**

| Role | Can do |
|---|---|
| University Super Admin | Everything. Add/remove campuses. Bootstrap-only. |
| Campus Manager | Oversee campuses, assign Campus Admins. |
| Catalog Manager | CRUD programs, courses, curriculum. |

**Campus scope** (one Campus Admin per campus)

| Role | Can do |
|---|---|
| Campus Admin | Update campus, add/remove sub-admins in own campus. |
| Courses Admin | Choose programs for campus, manage offerings. |
| Teachers Admin | Add/manage teachers. |
| Admissions Admin | Open windows and set merit rounds, enter entry test marks (batch), view merit lists, move sections. |
| Exams Admin | Exam events inside the campus term windows. |
| Finance Admin | Mark processing fee paid (*processing_completed*); mark enrollment fee paid (*accepted*). |
| Classes Admin | Manage classes, sections, attendance (later). |
| Timetable / Rooms Admin | Manage rooms, slot grid, schedule suggestions, saved timetable. |

**Not now (maybe later):** Registrar / Records, Auditor (read-only).

## Permissions (built)

| Permission | Meaning |
|---|---|
| `campus.read` / `campus.create` / `campus.update` / `campus.deactivate` | Campus records |
| `access.assign.university` | Grant university roles (Campus Manager, Catalog Manager) |
| `access.assign.campus_admin` | Grant / remove Campus Admin |
| `access.assign.campus` | Grant / remove campus sub-admins |
| `catalog.write` | Programs, courses, curriculum |
| `offering.write` | Campus offerings |
| `teachers.manage`, `admissions.manage`, `exams.manage`, `finance.mark_paid`, `classes.manage`, `timetable.manage` | One per sub-admin area |

## Role → permissions (built)

| Role | Scope | Permissions | Granted with |
|---|---|---|---|
| Super Admin | university | all | — (bootstrap only) |
| Campus Manager | university | campus.read, access.assign.campus_admin | access.assign.university |
| Catalog Manager | university | catalog.write | access.assign.university |
| Campus Admin | campus | campus.read, campus.update, access.assign.campus | access.assign.campus_admin |
| Courses / Teachers / Admissions / Exams / Finance / Classes / Timetable Admin | campus | its one area permission | access.assign.campus |

## Rules

- Campus Admin can assign only campus-scoped roles, only in own campus.
- To grant or remove a role you need its grant permission in that scope.
- At most one Campus Admin per campus (enforced atomically by the store).
- The same user cannot hold the same role in the same scope twice.
- Nobody assigns or removes their own roles.

## Entities (draft)

- **Role** — fixed in code: name + permission list.
- **RoleAssignment** — user + role + scope (`university` or
  `campus:{id}`) + assigned_by + assigned_at.
- **RoleAssignmentLog** — action (assign / remove) + assignment data +
  actor + time.

## Draft API

| Method | Route | Purpose |
|---|---|---|
| GET | /me/permissions | Permissions per scope, for the frontend |
| GET | /roles | List roles + their permissions |
| GET | /campuses/{code}/admins | List role assignments in campus |
| POST | /campuses/{code}/admins | Assign role to user in campus |
| DELETE | /campuses/{code}/admins/{assignmentId} | Remove assignment |
| POST | /university/admins | Assign university-scope role |
| GET | /campuses/{code}/admins/log | Assignment audit log for campus |

Campuses are keyed by their code (e.g. `PBK001`). Final contract is
agreed in M2-5.

## Build slices (each needs approval)

| Slice | Content | State |
|---|---|---|
| M2-1 | `access/domain`: permissions, roles, scopes, assignments, `Holds` / `HoldsAnywhere` / `CanGrant` | **Built** |
| M2-2 | `access/application` service (Assign, Remove, AssignmentsOf) + in-memory store with audit log | **Built** |
| M2-3 | Guard checks permissions from the spec | Planned, not built |
| M2-4 | Campus Admin becomes a role; drop campus admin record and mock user types; bootstrap Super Admin as user + role; user/campus directory adapters; wiring in `main.go` | Next |
| M2-5 | HTTP routes (assign, remove, list, log, `/me/permissions`, `/roles`) | Later |

### Current state (M2-1, M2-2)

- Code: `internal/modules/access/{domain, application, adapters/memory}`.
  Standard library only.
- Store: in-memory, one mutex; Add/Remove write the assignment and its
  audit entry in one step. Duplicate and one-Campus-Admin checks run
  under the same lock (tested with parallel assigns under `-race`).
- Not wired into the server yet. Routes still use the old user types
  (`super_admin`, `campus_admin`) until M2-4.

### M2-3 plan (decided, awaiting build approval)

- `httpx.PermissionChecker` interface (`KnownPermission`, `HasAll`);
  `Guard(spec, auth, checker)`; checker may be nil while no spec uses
  permissions.
- Spec entries may list user types (legacy, any-of, removed in M2-4) or
  permissions (all-of). Mixing both in one entry, or an unknown name,
  stops startup.
- Missing permission → 403. Lookup failure → 500.
- Adapter `access/adapters/authz`: wraps `AssignmentsOf` +
  `domain.HoldsAnywhere`.

## Open questions

- Can a Campus Admin log in while their campus is inactive?
