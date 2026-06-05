package controllers

import (
	"errors"

	adminconsoleService "cloudpsi-backend/internal/usecase/adminconsole"
	biService "cloudpsi-backend/internal/usecase/bi"
	dashboardService "cloudpsi-backend/internal/usecase/dashboard"
	inventoryService "cloudpsi-backend/internal/usecase/inventory"
	masterdataService "cloudpsi-backend/internal/usecase/masterdata"
)

func (c *Controllers) adminConsoleServiceOrError() (adminconsoleService.Contract, error) {
	if c.adminConsoleService == nil {
		return nil, errors.New("missing admin console service")
	}
	return c.adminConsoleService, nil
}

func (c *Controllers) biServiceOrError() (biService.Contract, error) {
	if c.biService == nil {
		return nil, errors.New("missing bi service")
	}
	return c.biService, nil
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
