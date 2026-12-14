package domain

import "slices"

// RoleID names a fixed role.
type RoleID string

const (
	// University scope.
	RoleSuperAdmin     RoleID = "super_admin"
	RoleCampusManager  RoleID = "campus_manager"
	RoleCatalogManager RoleID = "catalog_manager"

	// Campus scope.
	RoleCampusAdmin     RoleID = "campus_admin"
	RoleCoursesAdmin    RoleID = "courses_admin"
	RoleTeachersAdmin   RoleID = "teachers_admin"
	RoleAdmissionsAdmin RoleID = "admissions_admin"
	RoleExamsAdmin      RoleID = "exams_admin"
	RoleFinanceAdmin    RoleID = "finance_admin"
	RoleClassesAdmin    RoleID = "classes_admin"
	RoleTimetableAdmin  RoleID = "timetable_admin"
)

// Role is a fixed bundle of permissions, assignable in one scope kind.
//
// GrantedWith is the permission needed to assign the role. It is empty
// when the role cannot be granted through the API (Super Admin is
// bootstrap-only).
type Role struct {
	ID          RoleID
	Name        string
	ScopeKind   ScopeKind
	Permissions []Permission
	GrantedWith Permission
}

// Grantable reports whether the role may be assigned through the API.
func (r Role) Grantable() bool { return r.GrantedWith != "" }

// Has reports whether the role includes p.
func (r Role) Has(p Permission) bool { return slices.Contains(r.Permissions, p) }

// Roles returns the fixed role list. Each call returns fresh copies, so
// callers cannot change the catalogue.
func Roles() []Role {
	campusRole := func(id RoleID, name string, perms ...Permission) Role {
		return Role{ID: id, Name: name, ScopeKind: ScopeCampus, Permissions: perms, GrantedWith: PermAssignCampus}
	}

	return []Role{
		{
			ID: RoleSuperAdmin, Name: "University Super Admin", ScopeKind: ScopeUniversity,
			Permissions: AllPermissions(),
		},
		{
			ID: RoleCampusManager, Name: "Campus Manager", ScopeKind: ScopeUniversity,
			Permissions: []Permission{PermCampusRead, PermAssignCampusAdmin},
			GrantedWith: PermAssignUniversity,
		},
		{
			ID: RoleCatalogManager, Name: "Catalog Manager", ScopeKind: ScopeUniversity,
			Permissions: []Permission{PermCatalogWrite},
			GrantedWith: PermAssignUniversity,
		},
		{
			ID: RoleCampusAdmin, Name: "Campus Admin", ScopeKind: ScopeCampus,
			Permissions: []Permission{PermCampusRead, PermCampusUpdate, PermAssignCampus},
			GrantedWith: PermAssignCampusAdmin,
		},
		campusRole(RoleCoursesAdmin, "Courses Admin", PermOfferingWrite),
		campusRole(RoleTeachersAdmin, "Teachers Admin", PermTeachersManage),
		campusRole(RoleAdmissionsAdmin, "Admissions Admin", PermAdmissionsManage),
		campusRole(RoleExamsAdmin, "Exams Admin", PermExamsManage),
		campusRole(RoleFinanceAdmin, "Finance Admin", PermFinanceMarkPaid),
		campusRole(RoleClassesAdmin, "Classes Admin", PermClassesManage),
		campusRole(RoleTimetableAdmin, "Timetable / Rooms Admin", PermTimetableManage),
	}
}

// RoleByID returns the role with id, or ErrUnknownRole.
func RoleByID(id RoleID) (Role, error) {
	for _, r := range Roles() {
		if r.ID == id {
			return r, nil
		}
	}

	return Role{}, ErrUnknownRole
}
