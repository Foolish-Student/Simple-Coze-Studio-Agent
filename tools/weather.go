package tools

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

// WeatherTool 天气查询工具
type WeatherTool struct{}

// Name 工具名称
func (w *WeatherTool) Name() string {
	return "weather"
}

// Description 工具描述
func (w *WeatherTool) Description() string {
	return "查询指定城市的天气信息，包括温度、湿度、风速等"
}

// Parameters 工具参数定义
func (w *WeatherTool) Parameters() interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"city": map[string]interface{}{
				"type":        "string",
				"description": "要查询天气的城市名称，如：北京、上海、广州",
			},
			"date": map[string]interface{}{
				"type":        "string",
				"description": "查询日期，格式：YYYY-MM-DD，不填则查询今天",
			},
		},
		"required": []string{"city"},
	}
}

// Execute 执行工具
func (w *WeatherTool) Execute(ctx context.Context, args map[string]interface{}) (string, error) {
	city, ok := args["city"].(string)
	if !ok || city == "" {
		return "", fmt.Errorf("缺少必需参数: city")
	}

	date, _ := args["date"].(string)
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	// 模拟天气数据（实际应用中应该调用真实的天气 API）
	weather := generateMockWeather(city)

	result := fmt.Sprintf(`🌤️ %s 天气信息 (%s)

🌡️ 温度: %d°C
💧 湿度: %d%%
💨 风速: %d km/h
☁️ 天气: %s
🌅 日出: %s
🌇 日落: %s

空气质量: %s
紫外线指数: %s
建议: %s`,
		city, date,
		weather.Temperature,
		weather.Humidity,
		weather.WindSpeed,
		weather.Condition,
		weather.Sunrise,
		weather.Sunset,
		weather.AirQuality,
		weather.UVIndex,
		weather.Suggestion,
	)

	return result, nil
}

// WeatherData 天气数据结构
type WeatherData struct {
	Temperature int
	Humidity    int
	WindSpeed   int
	Condition   string
	Sunrise     string
	Sunset      string
	AirQuality  string
	UVIndex     string
	Suggestion  string
}

// generateMockWeather 生成模拟天气数据
func generateMockWeather(city string) *WeatherData {
	rand.Seed(time.Now().UnixNano())

	conditions := []string{"晴", "多云", "阴", "小雨", "中雨", "雷阵雨", "雪"}
	airQualities := []string{"优", "良", "轻度污染", "中度污染"}
	uvIndexes := []string{"弱", "中等", "强", "很强"}
	suggestions := []string{
		"天气不错，适合外出活动",
		"记得带伞，可能有雨",
		"空气质量一般，建议减少户外运动",
		"紫外线较强，注意防晒",
		"温度适宜，是个好天气",
	}

	return &WeatherData{
		Temperature: rand.Intn(35) + 5,  // 5-40度
		Humidity:    rand.Intn(60) + 30, // 30-90%
		WindSpeed:   rand.Intn(20) + 5,  // 5-25 km/h
		Condition:   conditions[rand.Intn(len(conditions))],
		Sunrise:     "06:30",
		Sunset:      "18:45",
		AirQuality:  airQualities[rand.Intn(len(airQualities))],
		UVIndex:     uvIndexes[rand.Intn(len(uvIndexes))],
		Suggestion:  suggestions[rand.Intn(len(suggestions))],
	}
}
