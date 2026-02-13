package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {

	//парсинг строки
	splitString := strings.Split(datastring, ",")
	if len(splitString) != 2 {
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
	ds.Steps = steps

	//парсинг продолжительности
	timeActiv, err := time.ParseDuration(splitString[1])
	if err != nil {
		return err
	}
	if timeActiv <= 0 {
		return errors.New("Wrong time ")
	}
	ds.Duration = timeActiv

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	//нахождение дистанции
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	if distance <= 0 {
		return "", errors.New("Wrong Distance")
	}

	//нахождение калорий
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories)
	return result, nil
}
