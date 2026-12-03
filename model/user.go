package model

type User struct {
	ID       uint `gorm:"primaryKey"`
	OidcId   string
	Username string
	Projects []ProjectPermission `gorm:"constraint:OnDelete:CASCADE;"`
}

type ProjectPermission struct {
	ID         uint `gorm:"primaryKey"`
	ProjectID  uint
	UserID     uint
	Permission uint // 0 = read, 1 = write, 2 = manage, 3 = owner
}
