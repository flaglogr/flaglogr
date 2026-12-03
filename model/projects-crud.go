package model

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

func (c *DBConnector) GetAllProjects(uid uint) ([]Project, error) {
	return gorm.G[Project](c.DB).Where("id IN (?)", c.DB.Table("project_permissions").Select("project_id").Where("user_id = ?", uid)).Find(ctx)
}

func (c *DBConnector) GetProject(id uint, uid uint) (Project, uint, error) {
	perm, err := gorm.G[ProjectPermission](c.DB).Where("user_id = ? AND project_id", uid, id).First(ctx)
	if err != nil {
		return Project{}, 0, err
	}
	project, err := gorm.G[Project](c.DB).Where("id = ?", id).First(ctx)
	return project, perm.Permission, nil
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

func (c *DBConnector) UpdateProject(id uint, req UpdateProjectRequest, uid uint) error {
	project, perm, err := c.GetProject(id, uid)
	if err != nil {
		return err
	}

	if perm < 1 {
		return errors.New("ERR_MISSING_PERMISSION")
	}

	project.Name = dereferenceOrDefault(req.Name, project.Name)
	project.UpdatedAt = time.Now()

	if err := c.DB.Save(&project).Error; err != nil {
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
	_, perm, err := c.GetProject(id, uid)
	if err != nil {
		return err
	}

	if perm < 2 {
		return errors.New("ERR_MISSING_PERMISSION")
	}

	err = c.DB.Transaction(func(tx *gorm.DB) error {
		if err := c.DB.Exec("DELETE FROM project_permissions WHERE project_id = ?", id).Error; err != nil {
			return err
		}

		if rows, err := gorm.G[Project](c.DB).Where("id = ?", id).Delete(ctx); err != nil || rows == 0 {
			return err
		}

		return nil
	})

	return err
}
