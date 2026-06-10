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
	Steps int
	TrainingType string
	Duration time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	splitData := strings.Split(datastring, ",")

	if len(splitData) != 3 {
		return fmt.Errorf("invalid data length\n")
	}

	t.Steps, err = strconv.Atoi(splitData[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w\n", err)
	}

	t.TrainingType = splitData[1]

	t.Duration, err = time.ParseDuration(splitData[2])
	if err != nil {
		return fmt.Errorf("ivalid duration format: %w\n", err)
	}

	if t.Steps <= 0 || t.Duration <= 0 {
		return fmt.Errorf("data <= 0\n")
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	switch t.TrainingType {
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("input parameters are incorrect: %w\n", err)
		}
		info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories)
		return info, nil
	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("input parameters are incorrect: %w\n", err)
		}
		info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories)
		return info, nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки\n")
	}
}