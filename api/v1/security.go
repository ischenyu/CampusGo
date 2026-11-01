package v1

// ---------------- 账号安全设置 / 两步验证 ----------------

type SecuritySettingsData struct {
	SecurityPhone     string `json:"securityPhone"`
	BackupEmail       string `json:"backupEmail"`
	SecurityQuestion  string `json:"securityQuestion"`
	HasSecurityAnswer bool   `json:"hasSecurityAnswer"`
	MFAEnabled        bool   `json:"mfaEnabled"`
}

type GetSecuritySettingsResponse struct {
	Response
	Data SecuritySettingsData
}

// UpdateSecurityRequest 更新密保手机 / 备用邮箱 / 密保问题，需验证当前密码。
type UpdateSecurityRequest struct {
	Password         string `json:"password" binding:"required"`
	SecurityPhone    string `json:"securityPhone"`
	BackupEmail      string `json:"backupEmail"`
	SecurityQuestion string `json:"securityQuestion"`
	SecurityAnswer   string `json:"securityAnswer"`
}

type MFASetupData struct {
	Secret     string `json:"secret"`
	OtpauthURL string `json:"otpauthUrl"`
}

type MFASetupResponse struct {
	Response
	Data MFASetupData
}

type MFAEnableRequest struct {
	Code string `json:"code" binding:"required"`
}

type MFADisableRequest struct {
	Password string `json:"password" binding:"required"`
	Code     string `json:"code"`
}

// LoginMFARequest 两步验证第二步：使用登录时下发的短期 mfaToken + 动态验证码换取访问令牌。
type LoginMFARequest struct {
	MFAToken string `json:"mfaToken" binding:"required"`
	Code     string `json:"code" binding:"required"`
}

type LoginMFAResponseData struct {
	AccessToken string `json:"accessToken"`
}

type LoginMFAResponse struct {
	Response
	Data LoginMFAResponseData
}
