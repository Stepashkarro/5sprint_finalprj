package daysteps

import (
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
	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 2 {
		return fmt.Errorf("error in daysteps.Parse(): количество элементов в строке с данными не равно 3")
	}

	ds.Steps, err = strconv.Atoi(dataSlice[0])
	if err != nil {
		return fmt.Errorf("error in daysteps.Parse(): %w", err)
	}
	if ds.Steps <= 0 {
		return fmt.Errorf("error in daysteps.Parse(): Количество Шагов не может быть <= 0")
	}

	ds.Duration, err = time.ParseDuration(dataSlice[1])
	if err != nil {
		return fmt.Errorf("error in daysteps.Parse(): %w", err)
	}
	if ds.Duration <= 0 {
		return fmt.Errorf("error in daysteps.Parse(): Продолжительность тренировки не может быть <= 0")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	if distance == 0 {
		return "", fmt.Errorf("error in daysteps.ActionInfo(): дистанция посчитана некорректно")
	}

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("error in daysteps.ActionInfo(): %w", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
