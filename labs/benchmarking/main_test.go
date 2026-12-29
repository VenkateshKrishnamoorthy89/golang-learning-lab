package main

import "testing"

func BenchmarkConcatenation(b *testing.B) {

	for b.Loop() {

		UsingConcatenation()
	}
}

func BenchmarkBuilder(b *testing.B) {

	for b.Loop() {

		UsingBuilder()
	}
}
