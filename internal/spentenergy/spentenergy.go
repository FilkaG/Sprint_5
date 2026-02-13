package spentenergy

import (
	"errors"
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
	//проверка времени
	if duration <= 0 {
		return 0, errors.New("Wrong time of activity")
	}
	//проверка количества шагов
	if steps <= 0 {
		return 0, errors.New("Wrong number of steps")
	}
	//проверка веса
	if weight <= 0 {
		return 0, errors.New("Wrong weight")
	}
	//проверка роста
	if height <= 0 {
		return 0, errors.New("Wrong height")
	}
	//расчет скорости
	speed := MeanSpeed(steps, height, duration)
	return (walkingCaloriesCoefficient * weight * speed * duration.Minutes()) / minInH, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	//проверка параметров
	if duration <= 0 {
		return 0, errors.New("Wrong time of activity")
	}
	//проверка количества шагов
	if steps <= 0 {
		return 0, errors.New("Wrong number of steps")
	}
	//проверка веса
	if weight <= 0 {
		return 0, errors.New("Wrong weight")
	}
	//проверка роста
	if height <= 0 {
		return 0, errors.New("Wrong height")
	}
	speed := MeanSpeed(steps, height, duration)
	return (weight * speed * duration.Minutes()) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	//проверка времени
	if duration <= 0 {
		return 0
	}
	//проверка количества шагов
	if steps <= 0 {
		return 0
	}
	//нахождение дистанции
	dist := Distance(steps, height)
	return dist / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLen := stepLengthCoefficient * height
	return (float64(steps) * stepLen) / mInKm
}
