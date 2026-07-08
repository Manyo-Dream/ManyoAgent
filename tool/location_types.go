package tool

import "fmt"

// IPAPIResponse ip-api.com 响应
type IPAPIResponse struct {
	City    string  `json:"city"`
	Region  string  `json:"regionName"`
	Country string  `json:"country"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Query   string  `json:"query"`
}

// Format 将 IP 定位数据格式化为中文文本
func (r *IPAPIResponse) Format() string {
	return fmt.Sprintf("IP: %s, 位置: %s %s %s (%.4f, %.4f)",
		r.Query, r.Country, r.Region, r.City, r.Lat, r.Lon)
}
