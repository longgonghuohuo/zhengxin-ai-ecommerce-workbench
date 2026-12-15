package model

// Platform is one target e-commerce channel. AspectRatio drives the requested
// output size and StyleHint nudges the visual register of the generated page.
type Platform struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	AspectRatio string `json:"aspectRatio"`
	StyleHint   string `json:"-"`
}

// Language is the language the generated artwork should render its text in.
type Language struct {
	Code string `json:"code"`
	Name string `json:"name"`
	// Hint names the language inside the generation prompt.
	Hint string `json:"-"`
}

var platforms = []Platform{
	{
		Code: "amazon", Name: "亚马逊", AspectRatio: "1024x1536",
		StyleHint: "面向亚马逊 A+ 页面，风格克制专业，背景以纯色或浅灰为主，避免促销贴纸和夸张标价。",
	},
	{
		Code: "taobao", Name: "淘宝", AspectRatio: "1024x1536",
		StyleHint: "面向淘宝/天猫详情页，风格更热闹一些，允许适度的色块分区和信息层级对比，但不要堆砌促销角标。",
	},
	{
		Code: "tiktok", Name: "TikTok Shop", AspectRatio: "1024x1536",
		StyleHint: "面向 TikTok Shop，风格年轻、对比强、视觉冲击力优先，适合在小屏上快速扫读。",
	},
	{
		Code: "independent", Name: "独立站", AspectRatio: "1024x1536",
		StyleHint: "面向品牌独立站，风格简洁高级，留白充足，弱化促销、强化品牌调性。",
	},
}

var languages = []Language{
	{Code: "zh", Name: "中文", Hint: "简体中文"},
	{Code: "en", Name: "英文", Hint: "英文"},
}

// Platforms returns a copy of the supported platform list.
func Platforms() []Platform {
	list := make([]Platform, len(platforms))
	copy(list, platforms)
	return list
}

// Languages returns a copy of the supported output language list.
func Languages() []Language {
	list := make([]Language, len(languages))
	copy(list, languages)
	return list
}

// FindPlatform looks up one platform by code.
func FindPlatform(code string) (Platform, bool) {
	for _, platform := range platforms {
		if platform.Code == code {
			return platform, true
		}
	}
	return Platform{}, false
}

// FindLanguage looks up one output language by code.
func FindLanguage(code string) (Language, bool) {
	for _, language := range languages {
		if language.Code == code {
			return language, true
		}
	}
	return Language{}, false
}
