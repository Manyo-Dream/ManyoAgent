package tool

import (
	"fmt"
	"strings"
)

// WttrResponse wttr.in 天气 API 完整响应
type WttrResponse struct {
	CurrentCondition []CurrentWeather `json:"current_condition"`
	Weather          []DailyWeather   `json:"weather"`
}

// CurrentWeather 当前天气
type CurrentWeather struct {
	TempC          string `json:"temp_C"`
	FeelsLikeC     string `json:"FeelsLikeC"`
	Humidity       string `json:"humidity"`
	Pressure       string `json:"pressure"`
	UVIndex        string `json:"uvIndex"`
	Visibility     string `json:"visibility"`
	WindSpeedKmph  string `json:"windspeedKmph"`
	WindDir16Point string `json:"winddir16Point"`
	CloudCover     string `json:"cloudcover"`
	PrecipMM       string `json:"precipMM"`
	WeatherDesc    []Desc `json:"weatherDesc"`
}

// DailyWeather 逐日预报
type DailyWeather struct {
	Date      string          `json:"date"`
	MaxTempC  string          `json:"maxtempC"`
	MinTempC  string          `json:"mintempC"`
	SunHour   string          `json:"sunHour"`
	UVIndex   string          `json:"uvIndex"`
	Astronomy []Astronomy     `json:"astronomy"`
	Hourly    []HourlyWeather `json:"hourly"`
}

// HourlyWeather 逐小时预报
type HourlyWeather struct {
	Time           string `json:"time"`
	TempC          string `json:"tempC"`
	FeelsLikeC     string `json:"FeelsLikeC"`
	Humidity       string `json:"humidity"`
	WindSpeedKmph  string `json:"windspeedKmph"`
	WindDir16Point string `json:"winddir16Point"`
	CloudCover     string `json:"cloudcover"`
	PrecipMM       string `json:"precipMM"`
	ChanceOfRain   string `json:"chanceofrain"`
	Visibility     string `json:"visibility"`
	UVIndex        string `json:"uvIndex"`
	Pressure       string `json:"pressure"`
	WeatherDesc    []Desc `json:"weatherDesc"`
}

// Astronomy 日出日落月出月落
type Astronomy struct {
	Sunrise  string `json:"sunrise"`
	Sunset   string `json:"sunset"`
	Moonrise string `json:"moonrise"`
	Moonset  string `json:"moonset"`
}

// Desc 天气描述
type Desc struct {
	Value string `json:"value"`
}

// Format 将天气数据格式化为中文文本
func (w *WttrResponse) Format(city string) string {
	var b strings.Builder

	// 当前天气
	if len(w.CurrentCondition) > 0 {
		c := w.CurrentCondition[0]
		desc := desc(c.WeatherDesc)
		fmt.Fprintf(&b, "[当前天气 - %s]\n", city)
		fmt.Fprintf(&b, "天气: %s  温度: %s°C  体感: %s°C\n", desc, c.TempC, c.FeelsLikeC)
		fmt.Fprintf(&b, "湿度: %s%%  气压: %shPa  风速: %s km/h %s\n",
			c.Humidity, c.Pressure, c.WindSpeedKmph, c.WindDir16Point)
		fmt.Fprintf(&b, "云量: %s%%  降雨: %smm  紫外线: %s  能见度: %skm\n\n",
			c.CloudCover, c.PrecipMM, c.UVIndex, c.Visibility)
	}

	b.WriteString("[三天预报]\n")
	for _, day := range w.Weather {
		sunrise, sunset := astro(day.Astronomy)
		fmt.Fprintf(&b, "%s  日出: %s  日落: %s\n", day.Date, sunrise, sunset)
		fmt.Fprintf(&b, "温度: %s°C ~ %s°C  日照: %sh  紫外线: %s\n",
			day.MinTempC, day.MaxTempC, day.SunHour, day.UVIndex)

		for _, h := range day.Hourly {
			d := desc(h.WeatherDesc)
			timeStr := h.Time
			if len(timeStr) > 2 {
				timeStr = timeStr[:len(timeStr)-2]
			}
			fmt.Fprintf(&b, " %s:00  %s %s°C(体感%s°C) 湿度%s%% %s风%s 云量%s%% 降雨%s%% %smm\n",
				timeStr, d, h.TempC, h.FeelsLikeC,
				h.Humidity, h.WindDir16Point, h.WindSpeedKmph,
				h.CloudCover, h.ChanceOfRain, h.PrecipMM,
			)
		}
	}
	return b.String()
}

func desc(d []Desc) string {
	if len(d) > 0 {
		return d[0].Value
	}
	return "未知"
}

func astro(a []Astronomy) (string, string) {
	if len(a) > 0 {
		return a[0].Sunrise, a[0].Sunset
	}
	return "", ""
}
