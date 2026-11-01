package v1

// ---------------- 通用批量操作 ----------------

type BatchDeleteRequest struct {
	IDs []uint `json:"ids" binding:"required" example:"[1,2,3]"`
}

type BatchDeleteResult struct {
	Deleted int      `json:"deleted"`
	Failed  int      `json:"failed"`
	Errors  []string `json:"errors"`
}

type BatchDeleteResponse struct {
	Response
	Data BatchDeleteResult
}

// ---------------- 班级 ----------------

type ClassDataItem struct {
	ID             uint     `json:"id"`
	DivisionID     uint     `json:"divisionId"`
	DivisionName   string   `json:"divisionName"`
	Name           string   `json:"name"`
	Code           string   `json:"code"`
	Remark         string   `json:"remark"`
	StudentCount   int64    `json:"studentCount"`
	AdminUserIDs   []uint   `json:"adminUserIds"`
	AdminUserNames []string `json:"adminUserNames"`
	CreatedAt      string   `json:"createdAt"`
	UpdatedAt      string   `json:"updatedAt"`
}

type GetClassesRequest struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	Keyword    string `form:"keyword"`
	DivisionID uint   `form:"divisionId"`
}

type GetClassesResponseData struct {
	List  []ClassDataItem `json:"list"`
	Total int64           `json:"total"`
}

type GetClassesResponse struct {
	Response
	Data GetClassesResponseData
}

type ClassCreateRequest struct {
	DivisionID uint   `json:"divisionId"`
	Name       string `json:"name" binding:"required" example:"高一(1)班"`
	Code       string `json:"code" example:"G1-01"`
	Remark     string `json:"remark"`
}

type ClassUpdateRequest struct {
	ID         uint   `json:"id" binding:"required"`
	DivisionID uint   `json:"divisionId"`
	Name       string `json:"name" binding:"required"`
	Code       string `json:"code"`
	Remark     string `json:"remark"`
}

type ClassDeleteRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

type ClassAdminsRequest struct {
	ClassID      uint   `json:"classId" binding:"required"`
	AdminUserIDs []uint `json:"adminUserIds"`
}

// ---------------- 学生 ----------------

type StudentDataItem struct {
	ID             uint   `json:"id"`
	ClassID        uint   `json:"classId"`
	ClassName      string `json:"className"`
	Name           string `json:"name"`
	StudentNo      string `json:"studentNo"`
	Gender         string `json:"gender"`
	TotalDeduction int    `json:"totalDeduction"`
	CreatedAt      string `json:"createdAt"`
	UpdatedAt      string `json:"updatedAt"`
}

type GetStudentsRequest struct {
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
	ClassID    uint   `form:"classId"`
	DivisionID uint   `form:"divisionId"`
	Keyword    string `form:"keyword"`
	Gender     string `form:"gender"`
}

type GetStudentsResponseData struct {
	List  []StudentDataItem `json:"list"`
	Total int64             `json:"total"`
}

type GetStudentsResponse struct {
	Response
	Data GetStudentsResponseData
}

type StudentCreateRequest struct {
	ClassID   uint   `json:"classId" binding:"required"`
	Name      string `json:"name" binding:"required"`
	StudentNo string `json:"studentNo"`
	Gender    string `json:"gender"`
}

type StudentUpdateRequest struct {
	ID        uint   `json:"id" binding:"required"`
	ClassID   uint   `json:"classId"`
	Name      string `json:"name" binding:"required"`
	StudentNo string `json:"studentNo"`
	Gender    string `json:"gender"`
}

type StudentDeleteRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

type StudentImportResult struct {
	Inserted int      `json:"inserted"`
	Updated  int      `json:"updated"`
	Skipped  int      `json:"skipped"`
	Errors   []string `json:"errors"`
}

type StudentImportResponse struct {
	Response
	Data StudentImportResult
}

type StudentExportRequest struct {
	ClassID    uint   `form:"classId"`
	DivisionID uint   `form:"divisionId"`
	Keyword    string `form:"keyword"`
}

// ---------------- 扣分记录 ----------------

type DeductionDataItem struct {
	ID          uint   `json:"id"`
	StudentID   uint   `json:"studentId"`
	StudentName string `json:"studentName"`
	StudentNo   string `json:"studentNo"`
	ClassID     uint   `json:"classId"`
	ClassName   string `json:"className"`
	Points      int    `json:"points"`
	Reason      string `json:"reason"`
	Operator    string `json:"operator"`
	OperatorID  uint   `json:"operatorId"`
	CreatedAt   string `json:"createdAt"`
}

type GetDeductionsRequest struct {
	Page      int    `form:"page"`
	PageSize  int    `form:"pageSize"`
	ClassID   uint   `form:"classId"`
	StudentID uint   `form:"studentId"`
	Keyword   string `form:"keyword"`
	StartDate string `form:"startDate"`
	EndDate   string `form:"endDate"`
}

type GetDeductionsResponseData struct {
	List  []DeductionDataItem `json:"list"`
	Total int64               `json:"total"`
}

type GetDeductionsResponse struct {
	Response
	Data GetDeductionsResponseData
}

type DeductionCreateRequest struct {
	StudentID uint   `json:"studentId" binding:"required"`
	Points    int    `json:"points" binding:"required,min=1"`
	Reason    string `json:"reason" binding:"required"`
}

type DeductionBatchItem struct {
	StudentID uint   `json:"studentId" binding:"required"`
	Points    int    `json:"points" binding:"required,min=1"`
	Reason    string `json:"reason" binding:"required"`
}

type DeductionBatchRequest struct {
	StudentIDs []uint               `json:"studentIds"`
	Points     int                  `json:"points"`
	Reason     string               `json:"reason"`
	Items      []DeductionBatchItem `json:"items"`
}

type DeductionDeleteRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

type DeductionExportRequest struct {
	ClassID   uint   `form:"classId"`
	StudentID uint   `form:"studentId"`
	Keyword   string `form:"keyword"`
	StartDate string `form:"startDate"`
	EndDate   string `form:"endDate"`
}

type TopStudentItem struct {
	Name      string `json:"name"`
	StudentNo string `json:"studentNo"`
	ClassName string `json:"className"`
	Points    int    `json:"points"`
}

type TrendItem struct {
	Date   string `json:"date"`
	Count  int64  `json:"count"`
	Points int64  `json:"points"`
}

type ClassStatItem struct {
	ClassID      uint   `json:"classId"`
	ClassName    string `json:"className"`
	StudentCount int64  `json:"studentCount"`
	RecordCount  int64  `json:"recordCount"`
	Points       int64  `json:"points"`
}

type StatisticsData struct {
	TotalStudents int64            `json:"totalStudents"`
	TotalRecords  int64            `json:"totalRecords"`
	TotalPoints   int64            `json:"totalPoints"`
	TopStudents   []TopStudentItem `json:"topStudents"`
	Trend         []TrendItem      `json:"trend"`
	ClassStats    []ClassStatItem  `json:"classStats"`
}

type GetStatisticsResponse struct {
	Response
	Data StatisticsData
}

// ---------------- 消息 ----------------

type MessageDataItem struct {
	ID        uint   `json:"id"`
	Text      string `json:"text"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type MessageCreateRequest struct {
	Text string `json:"text" binding:"required"`
}

type GetMessagesRequest struct {
	Cursor   uint `form:"cursor"`
	PageSize int  `form:"pageSize"`
}

type GetMessagesResponseData struct {
	List    []MessageDataItem `json:"list"`
	HasNext bool              `json:"hasNext"`
}

type GetMessagesResponse struct {
	Response
	Data GetMessagesResponseData
}

type MessageDeleteRequest struct {
	IDs []uint `json:"ids" binding:"required"`
}

// ---------------- 卡密 ----------------

type PinCodeDataItem struct {
	ID          string `json:"id"`
	IsActive    bool   `json:"isActive"`
	Duration    int64  `json:"duration"`
	ExpiresAt   string `json:"expiresAt"`
	ActivatedAt string `json:"activatedAt"`
	CreatedAt   string `json:"createdAt"`
}

type GetPinCodesRequest struct {
	Page     int   `form:"page"`
	PageSize int   `form:"pageSize"`
	IsActive *bool `form:"isActive"`
}

type GetPinCodesResponseData struct {
	List  []PinCodeDataItem `json:"list"`
	Total int64             `json:"total"`
}

type GetPinCodesResponse struct {
	Response
	Data GetPinCodesResponseData
}

type PinCodeCreateRequest struct {
	Num      int   `form:"num"`
	Duration int64 `form:"duration"`
}

type PinCodeActivateRequest struct {
	ID string `json:"id" binding:"required"`
}

// ---------------- 客户端记录 ----------------

type ClientNewRequest struct {
	AppInfo string `json:"appInfo" binding:"required"`
}

type ClientNewResponseData struct {
	RequestID string `json:"requestId"`
}

type ClientNewResponse struct {
	Response
	Data ClientNewResponseData
}

type ClientCloseRequest struct {
	RequestID string `json:"requestId" binding:"required"`
}

// ---------------- 密码 ----------------

type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}
