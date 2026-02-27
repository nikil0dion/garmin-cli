package format

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// Sleep formats sleep JSON data
func Sleep(data json.RawMessage) string {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return "нет данных по сну"
	}

	daily, ok := raw["dailySleepDTO"].(map[string]interface{})
	if !ok {
		return "нет данных по сну"
	}

	sleepSec := getFloat(daily, "sleepTimeSeconds")
	deepSec := getFloat(daily, "deepSleepSeconds")
	remSec := getFloat(daily, "remSleepSeconds")
	lightSec := getFloat(daily, "lightSleepSeconds")
	date := getString(daily, "calendarDate")

	hours := sleepSec / 3600
	deep := deepSec / 3600
	rem := remSec / 3600
	light := lightSec / 3600

	var score float64
	var quality string
	if scores, ok := daily["sleepScores"].(map[string]interface{}); ok {
		if overall, ok := scores["overall"].(map[string]interface{}); ok {
			score = getFloat(overall, "value")
		}
	}

	switch {
	case score >= 90:
		quality = "огонь 🔥"
	case score >= 80:
		quality = "хорошо ✅"
	case score >= 60:
		quality = "норм"
	case score > 0:
		quality = "хуёво 😴"
	default:
		quality = "нет оценки"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("💤 СОН (%s)\n\n", date))
	sb.WriteString(fmt.Sprintf("Всего: %.1fч\n", hours))
	sb.WriteString(fmt.Sprintf("Качество: %.0f%% %s\n\n", score, quality))
	sb.WriteString("Фазы:\n")
	sb.WriteString(fmt.Sprintf("• Глубокий: %.1fч\n", deep))
	sb.WriteString(fmt.Sprintf("• REM: %.1fч\n", rem))
	sb.WriteString(fmt.Sprintf("• Лёгкий: %.1fч\n", light))

	if avgHR := getFloat(daily, "avgHeartRate"); avgHR > 0 {
		sb.WriteString(fmt.Sprintf("\n❤️ Средний пульс: %.0f bpm\n", avgHR))
	}

	if respRate := getFloat(raw, "averageRespirationValue"); respRate > 0 {
		sb.WriteString(fmt.Sprintf("🫁 Дыхание: %.1f вдохов/мин\n", respRate))
	}

	return sb.String()
}

// BodyBattery formats body battery JSON data
func BodyBattery(data json.RawMessage) string {
	var arr []map[string]interface{}
	if err := json.Unmarshal(data, &arr); err != nil || len(arr) == 0 {
		return "нет данных по Body Battery"
	}

	bb := arr[0]
	date := getString(bb, "date")

	values, ok := bb["bodyBatteryValuesArray"].([]interface{})
	if !ok || len(values) == 0 {
		return "нет данных по Body Battery"
	}

	var vals []float64
	for _, v := range values {
		if pair, ok := v.([]interface{}); ok && len(pair) >= 2 {
			if val, ok := pair[1].(float64); ok && val > 0 {
				vals = append(vals, val)
			}
		}
	}

	if len(vals) == 0 {
		return "нет данных по Body Battery"
	}

	current := vals[len(vals)-1]
	highest := maxFloat(vals)
	lowest := minFloat(vals)

	var status string
	switch {
	case current >= 75:
		status = "заряжен 🔋"
	case current >= 50:
		status = "норм ⚡"
	case current >= 25:
		status = "садится 🪫"
	default:
		status = "сдох 💀"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🔋 BODY BATTERY (%s)\n\n", date))
	sb.WriteString(fmt.Sprintf("Текущий: %.0f%% %s\n", current, status))
	sb.WriteString(fmt.Sprintf("Макс: %.0f%% | Мин: %.0f%%\n", highest, lowest))

	charged := getFloat(bb, "charged")
	drained := getFloat(bb, "drained")
	if charged > 0 || drained > 0 {
		sb.WriteString(fmt.Sprintf("\n⚡ +%.0f%% заряд | 📉 -%.0f%% разряд\n", charged, drained))
	}

	return sb.String()
}

// Stress formats stress JSON data
func Stress(data json.RawMessage) string {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return "нет данных по стрессу"
	}

	date := getString(raw, "calendarDate")
	avg := getFloat(raw, "avgStressLevel")
	_ = getFloat(raw, "maxStressLevel") // available but we calculate peak from values

	values, ok := raw["stressValuesArray"].([]interface{})
	if !ok || len(values) == 0 {
		return "нет данных по стрессу"
	}

	// Group by time of day
	var morning, day, evening, night []float64
	var peakVal float64
	var peakHour int

	for _, v := range values {
		pair, ok := v.([]interface{})
		if !ok || len(pair) < 2 {
			continue
		}
		ts, _ := pair[0].(float64)
		val, _ := pair[1].(float64)
		if val <= 0 {
			continue
		}

		hour := int(ts/1000/3600+1) % 24

		if val > peakVal {
			peakVal = val
			peakHour = hour
		}

		switch {
		case hour >= 6 && hour < 12:
			morning = append(morning, val)
		case hour >= 12 && hour < 18:
			day = append(day, val)
		case hour >= 18 && hour < 22:
			evening = append(evening, val)
		default:
			night = append(night, val)
		}
	}

	levelLabel := func(v float64) string {
		switch {
		case v < 26:
			return "низкий ✅"
		case v < 40:
			return "средний"
		case v < 60:
			return "повышенный ⚠️"
		default:
			return "высокий ❌"
		}
	}

	avgVal := func(vals []float64) string {
		if len(vals) == 0 {
			return "—"
		}
		sum := 0.0
		for _, v := range vals {
			sum += v
		}
		avg := sum / float64(len(vals))
		return fmt.Sprintf("%.0f — %s", avg, levelLabel(avg))
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🧠 СТРЕСС ЗА ДЕНЬ (%s)\n\n", date))
	sb.WriteString(fmt.Sprintf("• Утро (6-12): %s\n", avgVal(morning)))
	sb.WriteString(fmt.Sprintf("• День (12-18): %s\n", avgVal(day)))
	sb.WriteString(fmt.Sprintf("• Вечер (18-22): %s\n", avgVal(evening)))
	sb.WriteString(fmt.Sprintf("• Ночь (22-6): %s\n\n", avgVal(night)))
	sb.WriteString(fmt.Sprintf("📈 Пик: %.0f в %d:00\n", peakVal, peakHour))
	sb.WriteString(fmt.Sprintf("📊 Средний: %.0f\n\n", avg))

	// Pattern detection
	morningAvg := avgFloat(morning)
	eveningAvg := avgFloat(evening)
	dayAvg := avgFloat(day)

	switch {
	case avg < 26:
		sb.WriteString("✅ Паттерн: спокойный день")
	case eveningAvg > morningAvg+10:
		sb.WriteString("⚠️ Паттерн: рост к вечеру")
	case dayAvg > morningAvg+10:
		sb.WriteString("⚠️ Паттерн: пик в середине дня")
	case avg >= 40:
		sb.WriteString("❌ Паттерн: напряжённый день")
	default:
		sb.WriteString("📊 Паттерн: стабильный")
	}

	return sb.String()
}

// Summary formats health summary JSON data
func Summary(data json.RawMessage) string {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return "нет данных"
	}

	date := getString(raw, "calendarDate")

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📊 СВОДКА (%s)\n\n", date))

	if steps := getFloat(raw, "totalSteps"); steps > 0 {
		goal := getFloat(raw, "dailyStepGoal")
		if goal == 0 {
			goal = 10000
		}
		pct := steps / goal * 100
		sb.WriteString(fmt.Sprintf("🚶 Шаги: %.0f / %.0f (%.0f%%)\n", steps, goal, pct))
	}

	if dist := getFloat(raw, "totalDistanceMeters"); dist > 0 {
		sb.WriteString(fmt.Sprintf("📏 Дистанция: %.1f км\n", dist/1000))
	}

	if cal := getFloat(raw, "totalKilocalories"); cal > 0 {
		sb.WriteString(fmt.Sprintf("🔥 Всего калорий: %.0f ккал\n", cal))
	}

	if active := getFloat(raw, "activeKilocalories"); active > 0 {
		sb.WriteString(fmt.Sprintf("🏃 Активные: %.0f ккал\n", active))
	}

	if rhr := getFloat(raw, "restingHeartRate"); rhr > 0 {
		sb.WriteString(fmt.Sprintf("❤️ Пульс покоя: %.0f bpm\n", rhr))
	}

	if maxHR := getFloat(raw, "maxHeartRate"); maxHR > 0 {
		sb.WriteString(fmt.Sprintf("❤️🔥 Макс пульс: %.0f bpm\n", maxHR))
	}

	if stress := getFloat(raw, "averageStressLevel"); stress > 0 {
		sb.WriteString(fmt.Sprintf("😰 Стресс: %.0f\n", stress))
	}

	bbLow := getFloat(raw, "bodyBatteryLowestValue")
	bbHigh := getFloat(raw, "bodyBatteryHighestValue")
	if bbHigh > 0 {
		sb.WriteString(fmt.Sprintf("🔋 Body Battery: %.0f-%.0f%%\n", bbLow, bbHigh))
	}

	moderate := getFloat(raw, "moderateIntensityMinutes")
	vigorous := getFloat(raw, "vigorousIntensityMinutes")
	if moderate > 0 || vigorous > 0 {
		sb.WriteString(fmt.Sprintf("⚡ Активность: %.0f умер + %.0f интенс мин\n", moderate, vigorous))
	}

	return sb.String()
}

// Activity formats activity JSON data
func Activity(data json.RawMessage) string {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return "нет данных по активности"
	}

	summary, ok := raw["summaryDTO"].(map[string]interface{})
	if !ok {
		summary = raw
	}

	name := getString(raw, "activityName")
	if name == "" {
		name = "Activity"
	}

	startTime := getString(summary, "startTimeLocal")
	date := ""
	time := ""
	if len(startTime) > 10 {
		parts := strings.Split(startTime, "T")
		date = parts[0]
		if len(parts) > 1 {
			time = strings.Split(parts[1], ".")[0]
		}
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("🏃 %s\n", name))
	sb.WriteString(fmt.Sprintf("📅 %s %s\n\n", date, time))
	sb.WriteString("📊 STATS\n")

	dist := getFloat(summary, "distance") / 1000
	sb.WriteString(fmt.Sprintf("• Distance: %.2f km\n", dist))

	duration := getFloat(summary, "duration") / 60
	mins := int(duration)
	secs := int((duration - float64(mins)) * 60)
	sb.WriteString(fmt.Sprintf("• Duration: %d:%02d\n", mins, secs))

	if dist > 0 && getFloat(summary, "poolLength") == 0 {
		pace := duration / dist
		paceMin := int(pace)
		paceSec := int((pace - float64(paceMin)) * 60)
		sb.WriteString(fmt.Sprintf("• Pace: %d:%02d /km\n", paceMin, paceSec))
	}

	if avgHR := getFloat(summary, "averageHR"); avgHR > 0 {
		sb.WriteString(fmt.Sprintf("• Avg HR: %.0f bpm\n", avgHR))
	}

	if maxHR := getFloat(summary, "maxHR"); maxHR > 0 {
		sb.WriteString(fmt.Sprintf("• Max HR: %.0f bpm\n", maxHR))
	}

	if cal := getFloat(summary, "calories"); cal > 0 {
		sb.WriteString(fmt.Sprintf("• Calories: %.0f kcal\n", cal))
	}

	if cadence := getFloat(summary, "averageRunningCadenceInStepsPerMinute"); cadence > 0 {
		sb.WriteString(fmt.Sprintf("• Cadence: %.0f spm\n", cadence))
	}

	if elev := getFloat(summary, "elevationGain"); elev > 0 {
		sb.WriteString(fmt.Sprintf("• Elevation: +%.0fm\n", elev))
	}

	if te := getFloat(summary, "trainingEffect"); te > 0 {
		sb.WriteString("\n💪 TRAINING EFFECT\n")
		sb.WriteString(fmt.Sprintf("• Aerobic: %.1f\n", te))
		if ate := getFloat(summary, "anaerobicTrainingEffect"); ate > 0 {
			sb.WriteString(fmt.Sprintf("• Anaerobic: %.1f\n", ate))
		}
		if load := getFloat(summary, "activityTrainingLoad"); load > 0 {
			sb.WriteString(fmt.Sprintf("• Training Load: %.0f\n", load))
		}
	}

	if poolLen := getFloat(summary, "poolLength"); poolLen > 0 {
		sb.WriteString("\n🏊 SWIMMING\n")
		sb.WriteString(fmt.Sprintf("• Pool: %.0fm\n", poolLen))
		sb.WriteString(fmt.Sprintf("• Lengths: %.0f\n", getFloat(summary, "numberOfActiveLengths")))
		sb.WriteString(fmt.Sprintf("• Total strokes: %.0f\n", getFloat(summary, "totalNumberOfStrokes")))
		sb.WriteString(fmt.Sprintf("• SWOLF: %.0f\n", getFloat(summary, "averageSWOLF")))
	}

	return sb.String()
}

// Helper functions
func getFloat(m map[string]interface{}, key string) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return 0
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func maxFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	m := vals[0]
	for _, v := range vals[1:] {
		if v > m {
			m = v
		}
	}
	return m
}

func minFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	m := vals[0]
	for _, v := range vals[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

func avgFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	return math.Round(sum / float64(len(vals)))
}
