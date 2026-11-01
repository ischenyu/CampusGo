package v1

// ---------------- 学部 ----------------

type DivisionDataItem struct {
	ID           uint     `json:"id"`
	Name         string   `json:"name"`
	Code         string   `json:"code"`
	Remark       string   `json:"remark"`
	Sort         int      `json:"sort"`
	ClassCount   int64    `json:"classCount"`
	StudentCount int64    `json:"studentCount"`
	ClassIDs     []uint   `json:"classIds"`
	ClassNames   []string `json:"classNames"`
	CreatedAt    string   `json:"createdAt"`
	UpdatedAt    string   `json:"updatedAt"`
}

type GetDivisionsResponseData struct {
	List []DivisionDataItem `json:"list"`
}

type GetDivisionsResponse struct {
	Response
	Data GetDivisionsResponseData
}

type DivisionCreateRequest struct {
	Name   string `json:"name" binding:"required" example:"高中部"`
	Code   string `json:"code" example:"GZ"`
	Remark string `json:"remark"`
	Sort   int    `json:"sort"`
}

type DivisionUpdateRequest struct {
	ID     uint   `json:"id" binding:"required"`
	Name   string `json:"name" binding:"required"`
	Code   string `json:"code"`
	Remark string `json:"remark"`
	Sort   int    `json:"sort"`
}

type DivisionDeleteRequest struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

// DivisionAssignClassesRequest 批量把班级划入学部；DivisionID 为 0 表示移出学部。
type DivisionAssignClassesRequest struct {
	DivisionID uint   `json:"divisionId"`
	ClassIDs   []uint `json:"classIds" binding:"required"`
}
