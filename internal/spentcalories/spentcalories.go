package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	info := strings.Split(data, ",")
	if len(info) != 3 {
		return 0, "", 0, errors.New("Incorrect length")
	}

	stepsStr := info[0]
	actionType := info[1]
	durationStr := info[2]

	steps, err := strconv.Atoi(stepsStr)
	if err != nil || steps <= 0 {
		return 0, "", 0, errors.New("Incorrect data")
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil || duration <= 0 {
		return 0, "", 0, errors.New("Error conversion of time")
	}
	return steps, actionType, duration, nil
}

func distance(steps int, height float64) float64 {
	lengthOfStep := height * stepLengthCoefficient
	totalDistance := lengthOfStep * float64(steps)
	return totalDistance / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration.Hours() <= 0 {
		return 0
	}
	kilometers := distance(steps, height)
	hours := duration.Hours()
	if hours == 0 {
		return 0
	}
	return kilometers / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activityType, duration, err := parseTraining(data)
	if err != nil {
		return "", err
	}
	var calories float64
	switch activityType {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Printf("error processing colories: %v", err)
		}
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Printf("error processing colories: %v", err)
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	speed := meanSpeed(steps, height, duration)
	result := fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		activityType, duration.Hours(), distance(steps, height), speed, calories,
	)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration.Minutes() <= 0 {
		return 0, errors.New("invalid input params")
	}
	speed := meanSpeed(steps, height, duration)
	calories := speed * weight * duration.Minutes() / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration.Minutes() <= 0 {
		return 0, errors.New("invalid input params")
	}
	speed := meanSpeed(steps, height, duration)
	calories := speed * weight * duration.Minutes() / minInH * walkingCaloriesCoefficient
	return calories, nil
}
