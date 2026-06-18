package compliance

import (
	"context"
	"testing"
)

func TestValidateInvestigation_strictEmpty(t *testing.T) {
	e := &Engine{Mode: "strict"}
	if err := e.ValidateInvestigation(context.Background(), ""); err == nil {
		t.Error("empty target should fail in strict mode")
	}
}

func TestValidateInvestigation_strictOK(t *testing.T) {
	e := &Engine{Mode: "strict"}
	if err := e.ValidateInvestigation(context.Background(), "example.com"); err != nil {
		t.Errorf("valid target rejected: %v", err)
	}
}
