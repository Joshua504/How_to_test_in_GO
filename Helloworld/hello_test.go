package main

import "testing"

func TestHello(t *testing.T) {
	t.Run("saying hello to people", func(t *testing.T) {
		got := Hello("chris", "")
		want := "Hello, chris"
	
		assertCorrectMessage(t, got, want)
	})	
	t.Run("saying hello to people 'with empty string'", func(t *testing.T) {
		got := Hello("", "")
		want := "Hello, chris"
	
		assertCorrectMessage(t, got, want)
	})
	t.Run("in spanish", func(t *testing.T) {
		got := Hello("bishop", "Spanish")
		want := "Hola, bishop"
	
		assertCorrectMessage(t, got, want)
	})
	t.Run("in french", func(t *testing.T) {
		got := Hello("ebuka", "French")
		want := "Bonjour, ebuka"
	
		assertCorrectMessage(t, got, want)
	})
	t.Run("in igbo", func(t *testing.T) {
		got := Hello("ebuka", "Igbo")
		want := "Kedu, ebuka"
	
		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want string){
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}