package actioninfo_test

import (
	"bytes"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/Yandex-Practicum/tracker/internal/actioninfo"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/trainings"
	"github.com/stretchr/testify/require"
)

func TestInfoContinuesAfterInvalidTraining(t *testing.T) {
	training := &trainings.Training{Personal: personaldata.Personal{Weight: 80, Height: 2}}
	require.True(t, errors.Is(training.Parse("abc,Бег,1h"), strconv.ErrSyntax))

	var logs bytes.Buffer
	previousLog := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(previousLog)

	path := filepath.Join(t.TempDir(), "stdout")
	output, err := os.Create(path)
	require.NoError(t, err)
	previousOutput := os.Stdout
	os.Stdout = output
	defer func() { os.Stdout = previousOutput }()

	actioninfo.Info([]string{"abc,Бег,1h", "1000,Плавание,1h", "1000,Бег,1h"}, training)
	require.NoError(t, output.Close())
	report, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "Тип тренировки: Бег\nДлительность: 1.00 ч.\nДистанция: 0.90 км.\nСкорость: 0.90 км/ч\nСожгли калорий: 72.00\n", string(report))
	require.Contains(t, logs.String(), "abc,Бег,1h")
	require.Contains(t, logs.String(), "неизвестный тип тренировки")
}
