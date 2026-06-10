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
	Steps int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	splitData := strings.Split(datastring, ",")

	if len(splitData) != 2 {
		return fmt.Errorf("invalid data length\n")
	}

	ds.Steps, err = strconv.Atoi(splitData[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w\n", err)
	}

	ds.Duration, err = time.ParseDuration(splitData[1])
	if err != nil {
		return fmt.Errorf("invalid duration format: %w\n", err)
	}

	if ds.Steps <= 0 || ds.Duration <= 0 {
		return fmt.Errorf("data <= 0\n")
	}

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("input parameters are incorrect: %w\n", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}