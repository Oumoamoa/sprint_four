package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию

	dataSlice := strings.Split(data, ",")
	if len(dataSlice) != 3 {
		return 0, "", 0, errors.New("invalid format error")
	}

	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("steps must be more than 0")
	}

	actionTime, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		return 0, "", 0, err
	}
	if actionTime <= 0 {
		return 0, "", 0, errors.New("duration must be more than 0")
	}

	return steps, dataSlice[1], actionTime, nil

}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	distanceSteps := float64(steps) * stepLength
	return distanceSteps / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	dataDistance := distance(steps, height)

	return dataDistance / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, action, actionTime, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}

	switch action {
	case "Бег":
		callories, err := RunningSpentCalories(steps, weight, height, actionTime)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", action, actionTime.Hours(), distance(steps, height), meanSpeed(steps, height, actionTime), callories), nil
	case "Ходьба":
		callories, err := WalkingSpentCalories(steps, weight, height, actionTime)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", action, actionTime.Hours(), distance(steps, height), meanSpeed(steps, height, actionTime), callories), nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight < 10.0 || height < 0.50 || duration <= 0 {
		return 0, errors.New("height, weight, and duration must not be below the minimum allowed values")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	callories := (duration.Minutes() * weight * averageSpeed) / minInH

	return callories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight < 10.0 || height < 0.50 || duration <= 0 {
		return 0, errors.New("height, weight, and duration must not be below the minimum allowed values")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	callories := (duration.Minutes() * weight * averageSpeed) / 60 * walkingCaloriesCoefficient

	return callories, nil
}
