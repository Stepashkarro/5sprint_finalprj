package trainings

import (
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
	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 3 {
		return fmt.Errorf("error in trainings.Parse(): количество элементов в строке с данными не равно 3")
	}

	t.Steps, err = strconv.Atoi(dataSlice[0])
	if err != nil {
		return fmt.Errorf("error in trainings.Parse(): %w", err)
	}
	if t.Steps <= 0 {
		return fmt.Errorf("error in trainings.Parse(): Количество Шагов не может быть <= 0")
	}

	t.TrainingType = dataSlice[1]

	t.Duration, err = time.ParseDuration(dataSlice[2])
	if err != nil {
		return fmt.Errorf("error in trainings.Parse(): %w", err)
	}
	if t.Duration <= 0 {
		return fmt.Errorf("error in trainings.Parse(): Продолжительность тренировки не может быть <= 0")
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	if distance == 0 || meanSpeed == 0 {
		return "", fmt.Errorf("error in trainings.ActionInfo(): дистанция и/или ср. скорость посчитана некорректно")
	}

	var calories float64
	var err error
	if t.TrainingType == "Ходьба" || t.TrainingType == "ходьба" {
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	} else if t.TrainingType == "Бег" || t.TrainingType == "бег" {
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	} else {
		return "", fmt.Errorf("error in trainings.ActionInfo(): неизвестный тип тренировки")
	}
	if err != nil {
		return "", fmt.Errorf("error in trainings.ActionInfo(): %w", err)
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, (t.Duration).Hours(), distance, meanSpeed, calories), nil
}
