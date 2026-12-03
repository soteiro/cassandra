package repository

import (
	"testing"
	"time"
)

func TestConstruirBuckets(t *testing.T) {
	loc := time.UTC

	gran1, b1 := construirBuckets(
		time.Date(2026, 11, 20, 0, 0, 0, 0, loc),
		time.Date(2026, 11, 20, 0, 0, 0, 0, loc),
	)
	if gran1 != "bloque4h" || len(b1) != 6 || b1[0].etiqueta != "00h" || b1[5].etiqueta != "20h" {
		t.Fatalf("1d inesperado: gran=%s len=%d", gran1, len(b1))
	}

	gran7, b7 := construirBuckets(
		time.Date(2026, 11, 14, 0, 0, 0, 0, loc),
		time.Date(2026, 11, 20, 0, 0, 0, 0, loc),
	)
	if gran7 != "dia" || len(b7) != 7 || b7[0].desdeStr != "2026-11-14" || b7[6].hastaStr != "2026-11-20" {
		t.Fatalf("7d inesperado: gran=%s len=%d", gran7, len(b7))
	}

	gran60, b60 := construirBuckets(
		time.Date(2026, 9, 20, 0, 0, 0, 0, loc),
		time.Date(2026, 11, 20, 0, 0, 0, 0, loc),
	)
	if gran60 != "semana" || len(b60) < 8 || b60[0].desdeStr != "2026-09-20" || b60[len(b60)-1].hastaStr != "2026-11-20" {
		t.Fatalf("60d inesperado: gran=%s len=%d", gran60, len(b60))
	}
}
