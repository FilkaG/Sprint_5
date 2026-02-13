package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	//парсинг строки
	splitString := strings.Split(datastring, ",")
	if len(splitString) != 3 {
		return errors.New("Wrong data")
	}

	//парсинг данных о количестве шагов
	steps, err := strconv.Atoi(splitString[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("Wrong number of steps ")
	}
	t.Steps = steps

	//парсинг продолжительности
	timeActiv, err := time.ParseDuration(splitString[2])
	if err != nil {
		return err
	}
	if timeActiv <= 0 {
		return errors.New("Wrong time ")
	}
	t.Duration = timeActiv

	t.TrainingType = splitString[1]
	return nil
}

func (t Training) ActionInfo() (string, error) {
	//нахождение и проверка дистанции
	dist := spentenergy.Distance(t.Steps, t.Height)
	if dist <= 0 {
		return "", errors.New("Wrong Distance")
	}

	//нахождение и проверка ср.скорости
	mean_speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if dist == 0 {
		return "", errors.New("Wrong Speed")
	}

	//определение типа тренировки
	training_type := t.TrainingType

	//подсчет калорий
	switch training_type {
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		} else {
			result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", training_type, t.Duration.Hours(), dist, mean_speed, calories)
			return result, nil
		}
	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		} else {
			result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", training_type, t.Duration.Hours(), dist, mean_speed, calories)
			return result, nil
		}
	default:
		return "", errors.New("Unknown type of training")
	}
}
