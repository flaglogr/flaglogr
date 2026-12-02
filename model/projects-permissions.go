package model

import (
	"errors"

	"gorm.io/gorm"
)

func (c *DBConnector) AddNewUserToProject(id uint, uidToAdd uint, permission uint, uid uint) error {
	if permission > 2 {
		return errors.New("ERR_ONLY_ONE_OWNER_ALLOWED")
	}

	// TODO: Write this function
	project, err := c.GetProject(id, uid)
	if err != nil {
		return err
	}

	executingUserPermissions, err := gorm.G[ProjectPermission](c.DB).Where("user_id = ? AND project_id = ?", uid, id).First(ctx)
	if err != nil {
		return err
	}

	if executingUserPermissions.Permission < 2 {
		return errors.New("ERR_MISSING_PERMISSION")
	}

	perms := ProjectPermission{
		ProjectID:  project.ID,
		UserID:     uidToAdd,
		Permission: permission,
	}

	if err := c.DB.Create(&perms).Error; err != nil {
		return err
	}
	return nil
}

func (c *DBConnector) RemoveUserFromProject(id uint, uidToRemove uint, uid uint) error {
	executingUserPermissions, err := gorm.G[ProjectPermission](c.DB).Where("user_id = ? AND project_id = ?", uid, id).First(ctx)
	if err != nil {
		return err
	}
	toRemoveUserPermissions, err := gorm.G[ProjectPermission](c.DB).Where("user_id = ? AND project_id = ?", uidToRemove, id).First(ctx)
	if err != nil {
		return err
	}

	if executingUserPermissions.Permission < 2 || executingUserPermissions.Permission < toRemoveUserPermissions.Permission {
		return errors.New("ERR_MISSING_PERMISSION")
	}

	if err := c.DB.Delete(&toRemoveUserPermissions).Error; err != nil {
		return err
	}
	return nil
}
