package main

import (
	"net/http/httptest"
	"testing"
)

func TestDispatchUnknown(t *testing.T) {
	s := &apiServer{}
	w := httptest.NewRecorder()
	s.dispatch(w, "nope", map[string]any{})
	if w.Code != 404 {
		t.Fatalf("got %d, want 404", w.Code)
	}
}
