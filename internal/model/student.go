package model

import "gorm.io/gorm"

// Class 班级。学生按班级隔离，管理员可被分配到一个或多个班级。
type Class struct {
	gorm.Model
	DivisionID uint `json:"divisionId" gorm:"column:division_id;not null;default:0;index;comment:'学部ID，0 表示未分配'"`
	// Division 仅用于业务展示（由仓储层手动组装），不生成外键约束：
	// division_id=0 表示未分配，无法满足外键（且 PostgreSQL 升级旧库时会因 0 值导致迁移失败）。
	Division *Division `json:"division,omitempty" gorm:"-"`
	Name     string    `json:"name" gorm:"column:name;type:varchar(100);not null;uniqueIndex;comment:'班级名称'"`
	Code     string    `json:"code" gorm:"column:code;type:varchar(50);index;comment:'班级编号'"`
	Remark   string    `json:"remark" gorm:"column:remark;type:varchar(255);comment:'备注'"`
}

func (m *Class) TableName() string {
	return "classes"
}

// Student 学生。
type Student struct {
	gorm.Model
	ClassID        uint   `json:"classId" gorm:"column:class_id;index;not null;comment:'班级ID'"`
	Class          *Class `json:"class,omitempty" gorm:"foreignKey:ClassID"`
	Name           string `json:"name" gorm:"column:name;type:varchar(100);not null;index;comment:'姓名'"`
	StudentNo      string `json:"studentNo" gorm:"column:student_no;type:varchar(50);index;comment:'学号'"`
	Gender         string `json:"gender" gorm:"column:gender;type:varchar(10);comment:'性别'"`
	TotalDeduction int    `json:"totalDeduction" gorm:"column:total_deduction;default:0;comment:'累计扣分'"`
}

func (m *Student) TableName() string {
	return "students"
}

// DeductionRecord 扣分记录。
type DeductionRecord struct {
	gorm.Model
	StudentID  uint     `json:"studentId" gorm:"column:student_id;index;not null;comment:'学生ID'"`
	Student    *Student `json:"student,omitempty" gorm:"foreignKey:StudentID"`
	ClassID    uint     `json:"classId" gorm:"column:class_id;index;not null;comment:'班级ID'"`
	Points     int      `json:"points" gorm:"column:points;not null;comment:'扣分数值'"`
	Reason     string   `json:"reason" gorm:"column:reason;type:varchar(255);not null;comment:'扣分原因'"`
	Operator   string   `json:"operator" gorm:"column:operator;type:varchar(100);not null;comment:'操作人员'"`
	OperatorID uint     `json:"operatorId" gorm:"column:operator_id;index;comment:'操作人员ID'"`
}

func (m *DeductionRecord) TableName() string {
	return "deduction_records"
}

// AdminUserClass 管理员与班级的多对多映射，用于多班级数据隔离。
type AdminUserClass struct {
	ID          uint `json:"id" gorm:"primaryKey;autoIncrement"`
	AdminUserID uint `json:"adminUserId" gorm:"column:admin_user_id;uniqueIndex:idx_admin_user_class;index;not null;comment:'管理员ID'"`
	ClassID     uint `json:"classId" gorm:"column:class_id;uniqueIndex:idx_admin_user_class;index;not null;comment:'班级ID'"`
}

func (m *AdminUserClass) TableName() string {
	return "admin_user_classes"
}
