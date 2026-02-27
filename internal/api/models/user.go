package models

type User struct {
	BaseModel
	Email     string     `gorm:"type:varchar(255);uniqueIndex"`
	Name      string     `gorm:"type:varchar(255);"`
	Password  string     `gorm:"type:varchar(255)"`
	UserRoles []UserRole `gorm:"foreignKey:UserID"`
}

type UserRole struct {
	UserID uint
	User   User `gorm:"foreignKey:UserID"`
	RoleID uint
	Role   Role `gorm:"foreignKey:RoleID"`
}

type Role struct {
	BaseModel
	Name        string       `gorm:"type:varchar(255);not null"`
	Permissions []Permission `gorm:"many2many:role_permission"`
}

type RolePermission struct {
	RoleID       uint       `gorm:"not null"`
	Role         Role       `gorm:"foreignKey:RoleID"`
	PermissionID uint       `gorm:"not null"`
	Permission   Permission `gorm:"foreignKey:PermissionID"`
}

func (RolePermission) TableName() string {
	return "role_permission"
}

type Permission struct {
	BaseModel
	Name  string `gorm:"type:varchar(255);not null"`
	Roles []Role `gorm:"many2many:role_permission"`
}

type UserPermission struct {
	BaseModel

	UserID uint `gorm:"type:int"`
	User   User `gorm:"foreignKey:UserID"`

	PermissionID uint       `gorm:"type:int"`
	Permission   Permission `gorm:"foreignKey:PermissionID"`
	IsGranted    bool       `gorm:"type:tinyint(1);default:0"`
	Reason       *string    `gorm:"type:varchar(255)"`

	CreatedByID *uint
	CreatedBy   *User `gorm:"foreignKey:CreatedByID;"`
	UpdatedByID *uint
	UpdatedBy   *User `gorm:"foreignKey:UpdatedByID;"`
	DeletedByID *uint
	DeletedBy   *User `gorm:"foreignKey:DeletedByID;"`
}
