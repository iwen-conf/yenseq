package controllers

import (
	"errors"

	activationService "cloudpsi-backend/internal/usecase/activation"
	adminconsoleService "cloudpsi-backend/internal/usecase/adminconsole"
	aiqueryService "cloudpsi-backend/internal/usecase/aiquery"
	backupService "cloudpsi-backend/internal/usecase/backup"
	biService "cloudpsi-backend/internal/usecase/bi"
	dashboardService "cloudpsi-backend/internal/usecase/dashboard"
	inventoryService "cloudpsi-backend/internal/usecase/inventory"
	masterdataService "cloudpsi-backend/internal/usecase/masterdata"
	orgmanagementService "cloudpsi-backend/internal/usecase/orgmanagement"
	setattachmentService "cloudpsi-backend/internal/usecase/settlementattachment"
	useradminService "cloudpsi-backend/internal/usecase/useradmin"
)

func (c *Controllers) activationServiceOrError() (activationService.Contract, error) {
	if c.activationService == nil {
		return nil, errors.New("missing activation service")
	}
	return c.activationService, nil
}

func (c *Controllers) adminConsoleServiceOrError() (adminconsoleService.Contract, error) {
	if c.adminConsoleService == nil {
		return nil, errors.New("missing admin console service")
	}
	return c.adminConsoleService, nil
}

func (c *Controllers) aiQueryServiceOrError() (aiqueryService.Contract, error) {
	if c.aiQueryService == nil {
		return nil, errors.New("missing ai query service")
	}
	return c.aiQueryService, nil
}

func (c *Controllers) biServiceOrError() (biService.Contract, error) {
	if c.biService == nil {
		return nil, errors.New("missing bi service")
	}
	return c.biService, nil
}

func (c *Controllers) backupServiceOrError() (backupService.Contract, error) {
	if c.backupService == nil {
		return nil, errors.New("missing backup service")
	}
	return c.backupService, nil
}

func (c *Controllers) dashboardServiceOrError() (dashboardService.Contract, error) {
	if c.dashboardService == nil {
		return nil, errors.New("missing dashboard service")
	}
	return c.dashboardService, nil
}

func (c *Controllers) inventoryServiceOrError() (inventoryService.Contract, error) {
	if c.inventoryService == nil {
		return nil, errors.New("missing inventory service")
	}
	return c.inventoryService, nil
}

func (c *Controllers) masterDataServiceOrError() (masterdataService.Contract, error) {
	if c.masterDataService == nil {
		return nil, errors.New("missing master data service")
	}
	return c.masterDataService, nil
}

func (c *Controllers) orgManagementServiceOrError() (orgmanagementService.Contract, error) {
	if c.orgManagementService == nil {
		return nil, errors.New("missing organization management service")
	}
	return c.orgManagementService, nil
}

func (c *Controllers) settlementAttachmentServiceOrError() (setattachmentService.Contract, error) {
	if c.settlementAttachmentService == nil {
		return nil, errors.New("missing settlement attachment service")
	}
	return c.settlementAttachmentService, nil
}

func (c *Controllers) userAdminServiceOrError() (useradminService.Contract, error) {
	if c.userAdminService == nil {
		return nil, errors.New("missing user admin service")
	}
	return c.userAdminService, nil
}
