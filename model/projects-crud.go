package model

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

func (c *DBConnector) GetAllProjects(uid uint) ([]Project, error) {
	return gorm.G[Project](c.DB).Where("user_id = ?", uid).Find(ctx)
}

func (c *DBConnector) GetProject(id uint, uid uint) (Project, error) {
	return gorm.G[Project](c.DB).Where("id = ? AND user_id = ?", id, uid).First(ctx)
}

func (c *DBConnector) GetProjectWithAPIKeys(id uint) (Project, error) {
	return gorm.G[Project](c.DB).Where("id = ?", id).Preload("APIKeys", nil).First(ctx)
}

func (c *DBConnector) GetProjectIdFromApiKey(apikey string) (uint, error) {
	key, err := gorm.G[APIKey](c.DB).Where("key = ?", apikey).First(ctx)
	if err != nil {
		return 0, err
	}
	return key.ProjectID, nil
}

func (c *DBConnector) UpdateProject(id uint, req UpdateProjectRequest, uid uint) bool {
	project, err := c.GetProject(id, uid)
	if err != nil {
		return false
	}

	project.Name = dereferenceOrDefault(req.Name, project.Name)
	project.UpdatedAt = time.Now()

	if c.DB.Save(&project).Error != nil {
		return false
	}
	return true
}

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

func (c *DBConnector) CreateProject(req CreateProjectRequest, userid uint) (uint, error) {
	project := Project{
		Name:      req.Name,
		UpdatedAt: time.Now(),
	}

	result := gorm.WithResult()
	err := gorm.G[Project](c.DB, result).Create(ctx, &project)
	if err != nil {
		return 0, err
	}

	perms := ProjectPermission{
		ProjectID:  project.ID,
		UserID:     userid,
		Permission: 3,
	}

	if err := c.DB.Create(&perms).Error; err != nil {
		return 0, err
	}

	return project.ID, nil
}

func (c *DBConnector) DeleteProject(id uint, uid uint) error {
	_, err := c.GetProject(id, uid)
	if err != nil {
		return err
	}

	if err := c.DB.Exec("DELETE FROM project_permissions WHERE project_id = ?", id).Error; err != nil {
		return err
	}

	if rows, err := gorm.G[Project](c.DB).Where("id = ?", id).Delete(ctx); err != nil || rows == 0 {
		return err
	}

	return nil
}
