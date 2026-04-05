package settings

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeAutoSpeedtestCron(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		cron       string
		expected   string
		normalized bool
	}{
		{
			name:       "daily schedule with non-zero minute",
			cron:       "15 5 * * *",
			expected:   "0 5 * * *",
			normalized: true,
		},
		{
			name:       "weekly schedule with non-zero minute",
			cron:       "30 7 * * 1",
			expected:   "0 7 * * 1",
			normalized: true,
		},
		{
			name:       "already normalized",
			cron:       "0 6 * * *",
			expected:   "0 6 * * *",
			normalized: true,
		},
		{
			name:       "invalid field count",
			cron:       "0 6 * *",
			expected:   "",
			normalized: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			normalizedCron, ok := normalizeAutoSpeedtestCron(tc.cron)
			assert.Equal(t, tc.normalized, ok)
			assert.Equal(t, tc.expected, normalizedCron)
		})
	}
}
