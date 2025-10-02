package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	stepLength = 0.65 // Длина одного шага в метрах
	mInKm      = 1000 // Количество метров в одном километре
)

func parsePackage(data string) (int, time.Duration, error) {
	info := strings.Split(data, ",")
	if len(info) != 2 {
		return 0, 0, errors.New("Incorrect length")
	}

	steps, err := strconv.Atoi(info[0])
	if err != nil || steps <= 0 {
		return 0, 0, errors.New("Not a number")
	}

	duration, err := time.ParseDuration(info[1])
	if err != nil || duration <= 0 {
		return 0, 0, errors.New("Error conversion of time")
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Printf("error in parsePackage: %v", err)
		return ""
	}
	distanceMeters := float64(steps) * stepLength
	distanceKilometers := distanceMeters / mInKm
	spentCalories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Printf("error in spentcalories.WalkingSpentCalories: %v", err)
		return ""
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceKilometers, spentCalories)
	return result
}
