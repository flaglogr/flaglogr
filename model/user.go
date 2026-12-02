package model

type User struct {
	ID       uint `gorm:"primaryKey"`
	OidcId   string
	Username string
	Projects []ProjectPermission `gorm:"many2many:project_permissions;"`
}

type ProjectPermission struct {
	ProjectID  uint `gorm:"primaryKey"`
	UserID     uint `gorm:"primaryKey"`
	Permission uint // 0 = read, 1 = write, 2 = manage, 3 = owner
}
