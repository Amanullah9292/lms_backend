package domain

// Permission is a fixed action name. Specs list these in `security`.
type Permission string

const (
	PermCampusRead       Permission = "campus.read"
	PermCampusCreate     Permission = "campus.create"
	PermCampusUpdate     Permission = "campus.update"
	PermCampusDeactivate Permission = "campus.deactivate"

	// Grant permissions: which roles the holder may assign.
	PermAssignUniversity  Permission = "access.assign.university"   // university roles
	PermAssignCampusAdmin Permission = "access.assign.campus_admin" // Campus Admin
	PermAssignCampus      Permission = "access.assign.campus"       // campus sub-admins

	PermCatalogWrite     Permission = "catalog.write"
	PermOfferingWrite    Permission = "offering.write"
	PermTeachersManage   Permission = "teachers.manage"
	PermAdmissionsManage Permission = "admissions.manage"
	PermExamsManage      Permission = "exams.manage"
	PermFinanceMarkPaid  Permission = "finance.mark_paid"
	PermClassesManage    Permission = "classes.manage"
	PermTimetableManage  Permission = "timetable.manage"
)

// AllPermissions returns every permission, in a new slice each call.
func AllPermissions() []Permission {
	return []Permission{
		PermCampusRead, PermCampusCreate, PermCampusUpdate, PermCampusDeactivate,
		PermAssignUniversity, PermAssignCampusAdmin, PermAssignCampus,
		PermCatalogWrite, PermOfferingWrite, PermTeachersManage,
		PermAdmissionsManage, PermExamsManage, PermFinanceMarkPaid,
		PermClassesManage, PermTimetableManage,
	}
}

// Known reports whether p is one of the fixed permissions.
func (p Permission) Known() bool {
	for _, k := range AllPermissions() {
		if p == k {
			return true
		}
	}

	return false
}
