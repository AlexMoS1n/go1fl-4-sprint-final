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
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	measurements := strings.Split(data, ",")
	if len(measurements) != 2 {
		return 0, 0, errors.New("Неверно переданы данные - между данными должна быть одна запятая")
	}

	if strings.TrimSpace(measurements[0]) != measurements[0] {
		return 0, 0, errors.New("В данных шагах содержатся недопустимые пробелы")
	}

	if strings.TrimSpace(measurements[len(measurements)-1]) != measurements[len(measurements)-1] {
		return 0, 0, errors.New("В данных времени активности содержатся недопустимые пробелы")
	}

	sumSteps, err := strconv.Atoi(strings.TrimSpace(measurements[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("Неудается преобразовать количество шагов из строки в целое число: %w", err)
	}

	if sumSteps <= 0 {
		return 0, 0, fmt.Errorf("Количество шагов не может быть отрицательным или нулевым значением. Получено значение: %d", sumSteps)
	}

	timeRun, err := time.ParseDuration(strings.TrimSpace(measurements[len(measurements)-1]))
	if err != nil {
		return 0, 0, fmt.Errorf("Не удается получить временя активности: %w", err)
	}

	if timeRun <= 0 {
		return 0, 0, errors.New("Время активности не может быть отрицательным или нулевым значением.")
	}

	return sumSteps, timeRun, nil
}

func DayActionInfo(data string, weight, height float64) string {
	sumSteps, timeRun, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	var distance float64 = stepLength * float64(sumSteps) / mInKm
	calories, err := spentcalories.WalkingSpentCalories(sumSteps, weight, height, timeRun)

	if err != nil {
		log.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", sumSteps, distance, calories)
}
