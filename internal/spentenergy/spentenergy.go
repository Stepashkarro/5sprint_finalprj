package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("error in spentenergy.WalkingSpentCalories: Количество Шагов не может быть <= 0")
	} else if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("error in spentenergy.WalkingSpentCalories: Вес и/или Рост пользователя не могут быть <= 0")
	} else if duration <= 0 {
		return 0, fmt.Errorf("error in spentenergy.WalkingSpentCalories: Продолжительность тренировки не может быть <= 0")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	calories := (weight * meanSpeed * float64(duration.Minutes())) / minInH
	return calories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("error in spentenergy.RunningSpentCalories: Количество Шагов не может быть <= 0")
	} else if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("error in spentenergy.RunningSpentCalories: Вес и/или Рост пользователя не могут быть <= 0")
	} else if duration <= 0 {
		return 0, fmt.Errorf("error in spentenergy.RunningSpentCalories: Продолжительность тренировки не может быть <= 0")
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	return (weight * meanSpeed * float64(duration.Minutes())) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || height <= 0 || duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	return distance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 {
		return 0
	}
	stepLength := height * stepLengthCoefficient
	return (float64(steps) * stepLength) / mInKm
}
