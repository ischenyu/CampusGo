package v1

// ---------------- 查课（晚自习） ----------------

// AttendanceClassItem 可录入晚自习的班级。
type AttendanceClassItem struct {
	ID           uint   `json:"id"`
	DivisionID   uint   `json:"divisionId"`
	DivisionName string `json:"divisionName"`
	Name         string `json:"name"`
	Code         string `json:"code"`
	StudentCount int64  `json:"studentCount"`
	Recorded     bool   `json:"recorded"`
	PresentCount int    `json:"presentCount"`
	AbsentCount  int    `json:"absentCount"`
	Status       string `json:"status"`
	Remark       string `json:"remark"`
}

type GetAttendanceClassesRequest struct {
	Date string `form:"date"`
}

type GetAttendanceClassesResponseData struct {
	Date string                `json:"date"`
	Mode string                `json:"mode"`
	List []AttendanceClassItem `json:"list"`
}

type GetAttendanceClassesResponse struct {
	Response
	Data GetAttendanceClassesResponseData
}

// AttendanceSubmitItem 单个班级的录入结果。
type AttendanceSubmitItem struct {
	ClassID      uint   `json:"classId" binding:"required"`
	PresentCount int    `json:"presentCount"`
	Status       string `json:"status"`
	Remark       string `json:"remark"`
}

// AttendanceSubmitRequest 提交一次查课录入（晚自习或自定义查课）。
type AttendanceSubmitRequest struct {
	Date     string                 `json:"date"`
	Mode     string                 `json:"mode"`
	ModeName string                 `json:"modeName"`
	Items    []AttendanceSubmitItem `json:"items" binding:"required"`
}

// AttendanceRecordItem 查课记录。
type AttendanceRecordItem struct {
	ID           uint   `json:"id"`
	ClassID      uint   `json:"classId"`
	ClassName    string `json:"className"`
	StudyDate    string `json:"studyDate"`
	Mode         string `json:"mode"`
	ModeName     string `json:"modeName"`
	PresentCount int    `json:"presentCount"`
	TotalCount   int    `json:"totalCount"`
	AbsentCount  int    `json:"absentCount"`
	Status       string `json:"status"`
	Remark       string `json:"remark"`
	Operator     string `json:"operator"`
	OperatorID   uint   `json:"operatorId"`
	CreatedAt    string `json:"createdAt"`
}

type AttendanceSubmitResponseData struct {
	Date   string                 `json:"date"`
	Mode   string                 `json:"mode"`
	Report string                 `json:"report"`
	Total  int                    `json:"total"`
	List   []AttendanceRecordItem `json:"list"`
}

type AttendanceSubmitResponse struct {
	Response
	Data AttendanceSubmitResponseData
}

type GetAttendancesRequest struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	ClassID    uint   `form:"classId"`
	DivisionID uint   `form:"divisionId"`
	Mode       string `form:"mode"`
	Date       string `form:"date"`
	StartDate  string `form:"startDate"`
	EndDate    string `form:"endDate"`
}

// AttendanceExportRequest 查课记录导出（报表）。
type AttendanceExportRequest struct {
	ClassID    uint   `form:"classId"`
	DivisionID uint   `form:"divisionId"`
	Mode       string `form:"mode"`
	Date       string `form:"date"`
	StartDate  string `form:"startDate"`
	EndDate    string `form:"endDate"`
}

type GetAttendancesResponseData struct {
	List   []AttendanceRecordItem `json:"list"`
	Total  int64                  `json:"total"`
	Report string                 `json:"report"`
	Date   string                 `json:"date"`
}

type GetAttendancesResponse struct {
	Response
	Data GetAttendancesResponseData
}

// AttendanceSummaryData 晚自习查课汇总（个人主页、查课模式头部使用）。
type AttendanceSummaryData struct {
	Date           string                 `json:"date"`
	Mode           string                 `json:"mode"`
	ClassCount     int64                  `json:"classCount"`
	StudentCount   int64                  `json:"studentCount"`
	TodayRecorded  int64                  `json:"todayRecorded"`
	TodayPresent   int64                  `json:"todayPresent"`
	TodayAbsent    int64                  `json:"todayAbsent"`
	TotalRecords   int64                  `json:"totalRecords"`
	TotalPresent   int64                  `json:"totalPresent"`
	LastRecordedAt string                 `json:"lastRecordedAt"`
	Recent         []AttendanceRecordItem `json:"recent"`
}

type GetAttendanceSummaryResponse struct {
	Response
	Data AttendanceSummaryData
}
