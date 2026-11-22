package auth

type Role string

const (
	RoleOwner              Role = "owner"
	RoleAdministrator      Role = "administrator"
	RoleMaintenanceManager Role = "maintenance_manager"
	RoleTechnician         Role = "technician"
	RoleOperator           Role = "operator"
	RoleViewer             Role = "viewer"
)

func IsValidRole(r string) bool {
	switch Role(r) {
	case RoleOwner, RoleAdministrator, RoleMaintenanceManager, RoleTechnician, RoleOperator, RoleViewer:
		return true
	default:
		return false
	}
}

func (r Role) CanManageOrganization() bool {
	return r == RoleOwner
}

func (r Role) CanManageFacilities() bool {
	return r == RoleOwner || r == RoleAdministrator
}

func (r Role) CanManageUsers() bool {
	return r == RoleOwner || r == RoleAdministrator
}

func (r Role) CanManageAssets() bool {
	return r == RoleOwner || r == RoleAdministrator || r == RoleMaintenanceManager
}

func (r Role) CanManageSchedules() bool {
	return r == RoleOwner || r == RoleAdministrator || r == RoleMaintenanceManager
}

func (r Role) CanManageEnergyWindows() bool {
	return r == RoleOwner || r == RoleAdministrator || r == RoleMaintenanceManager
}

func (r Role) CanCreateWorkOrders() bool {
	return r == RoleOwner || r == RoleAdministrator || r == RoleMaintenanceManager || r == RoleTechnician
}

func (r Role) CanAssignWorkOrders() bool {
	return r == RoleOwner || r == RoleAdministrator || r == RoleMaintenanceManager
}

func (r Role) CanUpdateWorkOrders() bool {
	return r == RoleOwner || r == RoleAdministrator || r == RoleMaintenanceManager || r == RoleTechnician
}

func (r Role) CanReportDowntime() bool {
	return r == RoleOwner || r == RoleAdministrator || r == RoleMaintenanceManager || r == RoleTechnician || r == RoleOperator
}

func (r Role) CanResolveDowntime() bool {
	return r == RoleOwner || r == RoleAdministrator || r == RoleMaintenanceManager || r == RoleTechnician || r == RoleOperator
}

func (r Role) CanViewReports() bool {
	return true // all valid roles can view reports scoped to their facility permissions
}
