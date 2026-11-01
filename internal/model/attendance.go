package model

import "gorm.io/gorm"

// 查课模式常量。
const (
	// AttendanceModeEvening 晚自习查课。
	AttendanceModeEvening = "evening"
	// AttendanceModeCustom 自定义查课（可自定义查课名称并记录班级状况）。
	AttendanceModeCustom = "custom"
	// AttendanceModeEveningName 晚自习默认展示名称。
	AttendanceModeEveningName = "晚自习"
)

// StudyAttendance 晚自习查课记录。
// 一次查课会为每个班级生成一条记录；同一班级同一天重复录入时覆盖旧记录。
type StudyAttendance struct {
	gorm.Model
	ClassID      uint   `json:"classId" gorm:"column:class_id;not null;index:idx_attendance_class_date;comment:'班级ID'"`
	ModeName     string `json:"modeName" gorm:"column:mode_name;type:varchar(50);comment:'查课类型名称，如晚自习/上午第二节课'"`
	ClassName    string `json:"className" gorm:"column:class_name;type:varchar(100);not null;comment:'班级名称（快照）'"`
	StudyDate    string `json:"studyDate" gorm:"column:study_date;type:varchar(10);not null;index:idx_attendance_class_date;comment:'查课日期 YYYY-MM-DD'"`
	Mode         string `json:"mode" gorm:"column:mode;type:varchar(20);default:'evening';comment:'查课模式：evening=晚自习，custom=自定义'"`
	PresentCount int    `json:"presentCount" gorm:"column:present_count;not null;default:0;comment:'实到人数'"`
	TotalCount   int    `json:"totalCount" gorm:"column:total_count;not null;default:0;comment:'应到人数'"`
	AbsentCount  int    `json:"absentCount" gorm:"column:absent_count;not null;default:0;comment:'缺勤人数'"`
	Status       string `json:"status" gorm:"column:status;type:varchar(100);comment:'班级状况'"`
	Remark       string `json:"remark" gorm:"column:remark;type:varchar(255);comment:'备注'"`
	Operator     string `json:"operator" gorm:"column:operator;type:varchar(100);comment:'记录人'"`
	OperatorID   uint   `json:"operatorId" gorm:"column:operator_id;index;comment:'记录人ID'"`
}

func (m *StudyAttendance) TableName() string {
	return "study_attendances"
}
