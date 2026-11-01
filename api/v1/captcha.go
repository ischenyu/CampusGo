package v1

// CaptchaPoint 用户点击的坐标（基于验证码原图尺寸）。
type CaptchaPoint struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// CaptchaData 行为验证码数据。
type CaptchaData struct {
	Key      string `json:"key"`
	Image    string `json:"image"`
	Thumb    string `json:"thumb"`
	Total    int    `json:"total"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	ExpireIn int    `json:"expireIn"`
	Enabled  bool   `json:"enabled"`
}

type CaptchaResponse struct {
	Response
	Data CaptchaData
}
