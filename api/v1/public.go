package v1

// ---------------- 公开信息（无需登录） ----------------

type PublicDeductionItem struct {
	ID          uint   `json:"id"`
	ClassName   string `json:"className"`
	StudentName string `json:"studentName"`
	Points      int    `json:"points"`
	Reason      string `json:"reason"`
	CreatedAt   string `json:"createdAt"`
}

type PublicDeductionData struct {
	Days         int                   `json:"days"`
	StartDate    string                `json:"startDate"`
	EndDate      string                `json:"endDate"`
	TotalRecords int64                 `json:"totalRecords"`
	TotalPoints  int64                 `json:"totalPoints"`
	List         []PublicDeductionItem `json:"list"`
}

type GetPublicDeductionsResponse struct {
	Response
	Data PublicDeductionData
}
