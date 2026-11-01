package v1

// ApiKeyDataItem 个人 API 密钥（列表中不返回明文密钥）。
type ApiKeyDataItem struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Prefix     string `json:"prefix"`
	Status     string `json:"status"`
	LastUsedAt string `json:"lastUsedAt"`
	ExpiresAt  string `json:"expiresAt"`
	CreatedAt  string `json:"createdAt"`
}

type GetApiKeysResponseData struct {
	List []ApiKeyDataItem `json:"list"`
}

type GetApiKeysResponse struct {
	Response
	Data GetApiKeysResponseData
}

type ApiKeyCreateRequest struct {
	Name          string `json:"name" binding:"required" example:"移动端脚本"`
	ExpiresInDays int    `json:"expiresInDays" example:"90"`
}

// ApiKeyCreateResponseData 创建成功时才会返回一次性明文密钥。
type ApiKeyCreateResponseData struct {
	ApiKeyDataItem
	Key string `json:"key"`
}

type ApiKeyCreateResponse struct {
	Response
	Data ApiKeyCreateResponseData
}

type ApiKeyDeleteRequest struct {
	ID uint `json:"id" binding:"required" example:"1"`
}
