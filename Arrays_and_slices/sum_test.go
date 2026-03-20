package main

import (
	"reflect"
	"slices"
	"testing"
)

func TestSum(t *testing.T) {
	checkSums := func(t testing.TB, got, want []int) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v want %v", got, want)
		}
	}

	t.Run("Sum Test", func(t *testing.T) {
		num := []int{1, 2, 3}
		got := Sum(num)
		want := 6

		if got != want {
			t.Errorf("got %d want %d given, %v", got, want, num)
		}
	})

	t.Run("SumAll Test", func(t *testing.T) {
		got := SumAll([]int{1, 2}, []int{0, 9})
		want := []int{3, 9}

		if !slices.Equal(got, want) {
			t.Errorf("got %v want %v", got, want)
		}
	})

	t.Run("SumAllTail", func(t *testing.T) {
		got := SumAllTails([]int{1, 2, 2}, []int{0, 9, 1})
		want := []int{4, 10}

		checkSums(t, got, want)

	})

	t.Run("safely sum empty slices", func(t *testing.T) {
		got := SumAllTails([]int{}, []int{3, 4, 5})
		want := []int{0, 9}

		checkSums(t, got, want)
	})

}
