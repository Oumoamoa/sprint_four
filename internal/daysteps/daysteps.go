package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию

	dataSlice := strings.Split(data, ",")

	if len(dataSlice) != 2 {
		return 0, 0, fmt.Errorf("неверный формат вводных данных")
	}

	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return 0, 0, err
	}

	if steps <= 0 {
		return 0, 0, fmt.Errorf("количество шагов должно быть больше нуля")
	}

	walkTime, err := time.ParseDuration(dataSlice[1])
	if err != nil {
		return 0, 0, err
	}
	if walkTime <= 0 {
		return 0, 0, fmt.Errorf("продолжительность должна быть больше нуля")
	}

	return steps, walkTime, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию

	steps, walkTime, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	if steps <= 0 {
		return ""
	}
	distance := float64(steps) * stepLength / float64(mInKm)

	callories, err := spentcalories.WalkingSpentCalories(steps, weight, height, walkTime)
	if err != nil {
		log.Println(err)
		return ""

	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, callories)

}
