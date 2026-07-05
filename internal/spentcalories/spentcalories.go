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
	activityKit := strings.Split(data, ",")
	if len(activityKit) != 3 {
		return 0, "", 0, errors.New("Неверно переданы данные - между данными должны быть две запятых")
	}

	sumSteps, err := strconv.Atoi(strings.TrimSpace(activityKit[0]))
	if err != nil {
		return 0, "", 0, fmt.Errorf("Неудается преобразовать количество шагов из строки в целое число: %w", err)
	}

	if sumSteps <= 0 {
		return 0, "", 0, fmt.Errorf("Количество шагов не может быть отрицательным или нулевым значением. Получено значение: %d", sumSteps)
	}

	activityType := strings.TrimSpace(activityKit[1])
	if activityType == "" {
		return 0, "", 0, errors.New("Активность не может быть пустой")
	}

	timeRun, err := time.ParseDuration(strings.TrimSpace(activityKit[len(activityKit)-1]))
	if err != nil {
		return 0, "", 0, fmt.Errorf("Не удается получить временя активности: %w", err)
	}

	if timeRun <= 0 {
		return 0, "", 0, errors.New("Время активности не может быть отрицательным или нулевым значением.")
	}

	return sumSteps, activityType, timeRun, nil
}

func distance(steps int, height float64) float64 {
	return height * stepLengthCoefficient * float64(steps) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	return distance(steps, height) / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	sumSteps, activityType, timeRun, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var calories float64

	switch activityType {
	case "Бег":
		calories, err = RunningSpentCalories(sumSteps, weight, height, timeRun)

	case "Ходьба":
		calories, err = WalkingSpentCalories(sumSteps, weight, height, timeRun)

	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activityType, timeRun.Hours(), distance(sumSteps, height), meanSpeed(sumSteps, height, timeRun), calories), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("Один или несколько параметров имеют недопустимое значение (нулевое или отрицательное), шаги - %d, вес - %.2f, рост - %.2f, время активности - %d", steps, weight, height, duration)
	}
	return meanSpeed(steps, height, duration) * duration.Minutes() * weight / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	return calories * walkingCaloriesCoefficient, nil
}
