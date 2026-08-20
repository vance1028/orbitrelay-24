package domain

import "testing"

func TestNormalizeLabelsCopiesAndCleansValues(t *testing.T) {
	labels := map[string]string{" Satellite ": " North ", "": "ignored", "empty": " "}
	got := NormalizeLabels(labels)
	if got["satellite"] != "North" || len(got) != 1 {
		t.Fatalf("labels=%v", got)
	}
	got["satellite"] = "changed"
	if labels[" Satellite "] != " North " {
		t.Fatal("source labels were mutated")
	}
}
