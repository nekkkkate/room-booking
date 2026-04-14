package unit_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"room-booking/internal/service"
)

func TestGenerateSlots_Monday(t *testing.T) {
	from := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	slots := service.GenerateSlots([]int{1}, "09:00", "11:00", from, 7)

	require.Len(t, slots, 4)
	assert.Equal(t, time.Date(2024, 6, 10, 9, 0, 0, 0, time.UTC), slots[0].Start)
	assert.Equal(t, time.Date(2024, 6, 10, 9, 30, 0, 0, time.UTC), slots[0].End)
	assert.Equal(t, time.Date(2024, 6, 10, 10, 30, 0, 0, time.UTC), slots[3].Start)
	assert.Equal(t, time.Date(2024, 6, 10, 11, 0, 0, 0, time.UTC), slots[3].End)
}

func TestGenerateSlots_MultipleWeekdays(t *testing.T) {
	from := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	slots := service.GenerateSlots([]int{1, 3}, "10:00", "11:00", from, 7)

	require.Len(t, slots, 4)
}

func TestGenerateSlots_NoMatchingDay(t *testing.T) {
	from := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	slots := service.GenerateSlots([]int{7}, "09:00", "09:30", from, 6)
	assert.Empty(t, slots)
}

func TestGenerateSlots_SlotBoundary(t *testing.T) {
	from := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	slots := service.GenerateSlots([]int{1}, "09:00", "09:30", from, 1)
	require.Len(t, slots, 1)
	assert.Equal(t, time.Date(2024, 6, 10, 9, 0, 0, 0, time.UTC), slots[0].Start)
	assert.Equal(t, time.Date(2024, 6, 10, 9, 30, 0, 0, time.UTC), slots[0].End)
}

func TestGenerateSlots_ZeroDays(t *testing.T) {
	from := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	slots := service.GenerateSlots([]int{1, 2, 3, 4, 5}, "09:00", "17:00", from, 0)
	assert.Empty(t, slots)
}

func TestGenerateSlots_AllWeekdaysWeek(t *testing.T) {
	from := time.Date(2024, 6, 10, 0, 0, 0, 0, time.UTC)
	slots := service.GenerateSlots([]int{1, 2, 3, 4, 5}, "09:00", "17:00", from, 7)
	assert.Len(t, slots, 80)
}

func TestGenerateSlots_Sunday(t *testing.T) {
	from := time.Date(2024, 6, 16, 0, 0, 0, 0, time.UTC)
	slots := service.GenerateSlots([]int{7}, "10:00", "12:00", from, 1)
	require.Len(t, slots, 4)
}
