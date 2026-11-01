package v1

// ---------------- 学生周报 ----------------

type WeeklyClassAttendanceItem struct {
	ClassID   uint   `json:"classId"`
	ClassName string `json:"className"`
	Present   int64  `json:"present"`
	Absent    int64  `json:"absent"`
	Records   int64  `json:"records"`
}

type WeeklyAttendanceSummary struct {
	Records int64                       `json:"records"`
	Present int64                       `json:"present"`
	Absent  int64                       `json:"absent"`
	Classes []WeeklyClassAttendanceItem `json:"classes"`
}

type WeeklyDeductionSummary struct {
	Records     int64            `json:"records"`
	Points      int64            `json:"points"`
	TopStudents []TopStudentItem `json:"topStudents"`
	ClassStats  []ClassStatItem  `json:"classStats"`
}

type WeeklyReportSummary struct {
	ClassCount   int64                   `json:"classCount"`
	StudentCount int64                   `json:"studentCount"`
	Attendance   WeeklyAttendanceSummary `json:"attendance"`
	Deductions   WeeklyDeductionSummary  `json:"deductions"`
}

type WeeklyReportData struct {
	ID          uint                `json:"id"`
	Title       string              `json:"title"`
	PeriodStart string              `json:"periodStart"`
	PeriodEnd   string              `json:"periodEnd"`
	Content     string              `json:"content"`
	Summary     WeeklyReportSummary `json:"summary"`
	CreatedAt   string              `json:"createdAt"`
	UpdatedAt   string              `json:"updatedAt"`
}

type GetWeeklyReportsRequest struct {
	Page     int `form:"page"`
	PageSize int `form:"pageSize"`
}

type GetWeeklyReportsResponseData struct {
	List  []WeeklyReportData `json:"list"`
	Total int64              `json:"total"`
}

type GetWeeklyReportsResponse struct {
	Response
	Data GetWeeklyReportsResponseData
}

type GenerateWeeklyReportRequest struct {
	WeekStart string `json:"weekStart" example:"2026-10-26"`
}

type GenerateWeeklyReportResponse struct {
	Response
	Data WeeklyReportData
}

type GetWeeklyReportRequest struct {
	ID uint `form:"id" binding:"required"`
}

type GetWeeklyReportResponse struct {
	Response
	Data WeeklyReportData
}

type WeeklyReportDeleteRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}
