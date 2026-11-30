package actioninfo

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func ParseStepsAndDuration(stepsText, durationText string) (int, time.Duration, error) {
	steps, err := strconv.Atoi(stepsText)
	if err != nil {
		return 0, 0, fmt.Errorf("число шагов: %w", err)
	}
	if steps <= 0 {
		return 0, 0, fmt.Errorf("ожидалось положительное число шагов, получено %q", stepsText)
	}
	duration, err := time.ParseDuration(durationText)
	if err != nil {
		return 0, 0, fmt.Errorf("длительность: %w", err)
	}
	if duration <= 0 {
		return 0, 0, fmt.Errorf("ожидалась положительная длительность, получено %q", durationText)
	}
	return steps, duration, nil
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("Запись %q: %v", data, err)
			continue
		}
		report, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Запись %q: %v", data, err)
			continue
		}
		fmt.Println(strings.TrimSuffix(report, "\n"))
	}
}
