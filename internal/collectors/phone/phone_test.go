package phone

import (
	"context"
	"testing"
)

func TestCollector_validPhone(t *testing.T) {
	c := Collector{}
	r, err := c.Run(context.Background(), "+1 (415) 555-2671")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Entities) != 1 {
		t.Fatalf("expected 1 entity, got %d", len(r.Entities))
	}
	valid, _ := r.Entities[0]["valid_format"].(bool)
	if !valid {
		t.Error("expected valid phone format")
	}
}

func TestCollector_name(t *testing.T) {
	if (Collector{}).Name() != "phone" {
		t.Error("wrong collector name")
	}
}
