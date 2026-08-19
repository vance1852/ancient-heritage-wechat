package domain

import "testing"

func TestNormalizeLabelsCopiesAndCleansValues(t *testing.T) {
	labels := map[string]string{" Manuscript ": " North ", "": "ignored", "empty": " "}
	got := NormalizeLabels(labels)
	if got["manuscript"] != "North" || len(got) != 1 {
		t.Fatalf("labels=%v", got)
	}
	got["manuscript"] = "changed"
	if labels[" Manuscript "] != " North " {
		t.Fatal("source labels were mutated")
	}
}
